// Package grpcx discovers gRPC services (from .proto source or server reflection) and invokes
// their methods dynamically, without generated code or an external protoc.
package grpcx

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/bufbuild/protocompile"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	defaultCallTimeout = 15 * time.Second
	discoverTimeout    = 15 * time.Second

	// maxRecvMsgBytes raises grpc-go's 4 MiB default receive limit for large responses.
	maxRecvMsgBytes = 32 << 20
)

// Client discovers gRPC services via .proto source compilation or server reflection
// and executes dynamic RPCs (unary and streaming) without requiring external protoc binaries.
type Client struct{}

// NewClient creates a gRPC dynamic invocation client.
func NewClient() *Client {
	return &Client{}
}

// DiscoverServices lists all RPC methods from either protoContent (if non-empty) or live server reflection.
func (c *Client) DiscoverServices(
	ctx context.Context,
	target string,
	protoContent string,
	useTLS bool,
	insecureTLS bool,
) ([]domain.GRPCMethodInfo, error) {
	files, err := discoverFiles(ctx, target, protoContent, useTLS, insecureTLS)
	if err != nil {
		return nil, err
	}

	methods := make([]domain.GRPCMethodInfo, 0)
	files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		methods = append(methods, describeServices(fd)...)
		return true
	})

	sort.Slice(methods, func(i, j int) bool {
		return methods[i].FullMethod < methods[j].FullMethod
	})

	return methods, nil
}

func discoverFiles(ctx context.Context, target, protoContent string, useTLS, insecureTLS bool) (*protoregistry.Files, error) {
	if strings.TrimSpace(protoContent) != "" {
		return compileProtoText(ctx, protoContent)
	}

	conn, err := dialGRPC(target, useTLS, insecureTLS, false, "", "")
	if err != nil {
		return nil, err
	}

	defer conn.Close()

	reflCtx := ctx
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		reflCtx, cancel = context.WithTimeout(ctx, discoverTimeout)
		defer cancel()
	}

	return fetchReflectionFiles(reflCtx, conn)
}

// describeServices lists the methods of one file, skipping the reflection service itself.
func describeServices(fd protoreflect.FileDescriptor) []domain.GRPCMethodInfo {
	var methods []domain.GRPCMethodInfo

	svcs := fd.Services()
	for i := 0; i < svcs.Len(); i++ {
		svc := svcs.Get(i)
		svcName := string(svc.FullName())
		if strings.HasPrefix(svcName, "grpc.reflection.") {
			continue
		}

		ms := svc.Methods()
		for j := 0; j < ms.Len(); j++ {
			m := ms.Get(j)
			methods = append(methods, domain.GRPCMethodInfo{
				Service:         svcName,
				Method:          string(m.Name()),
				FullMethod:      svcName + "/" + string(m.Name()),
				SampleInputJSON: buildSampleInputJSON(m.Input()),
				ClientStreaming: m.IsStreamingClient(),
				ServerStreaming: m.IsStreamingServer(),
			})
		}
	}

	return methods
}

// InvokeUnary executes a gRPC method using JSON marshaling onto dynamicpb descriptors. Despite
// the name it also drives streaming methods: a client-streaming request body is a JSON array of
// messages, and a streaming response is returned as a JSON array of the received messages.
func (c *Client) InvokeUnary(ctx context.Context, req domain.GRPCInvokeRequest) (domain.GRPCInvokeResult, error) {
	return c.Invoke(ctx, req)
}

// Invoke executes any gRPC method kind; see InvokeUnary for the streaming conventions.
func (c *Client) Invoke(ctx context.Context, req domain.GRPCInvokeRequest) (domain.GRPCInvokeResult, error) {
	svcName, methodName, ok := strings.Cut(strings.TrimPrefix(req.ServiceMethod, "/"), "/")
	if !ok || svcName == "" || methodName == "" {
		return domain.GRPCInvokeResult{}, fmt.Errorf("invalid serviceMethod %q (expected pkg.Service/Method)", req.ServiceMethod)
	}

	timeout := time.Duration(req.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultCallTimeout
	}

	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	outgoing, err := buildOutgoingMetadata(req.Metadata)
	if err != nil {
		return domain.GRPCInvokeResult{}, err
	}

	if len(outgoing) > 0 {
		callCtx = metadata.NewOutgoingContext(callCtx, outgoing)
	}

	conn, err := dialGRPC(req.Target, req.UseTLS, req.InsecureTLS, req.ProxyOff, req.ProxyURL, req.ProxyBypass)
	if err != nil {
		return domain.GRPCInvokeResult{}, err
	}

	defer conn.Close()

	files, err := loadFiles(callCtx, conn, req.ProtoContent)
	if err != nil {
		return domain.GRPCInvokeResult{}, err
	}

	md, err := findMethod(files, svcName, methodName, req.ServiceMethod)
	if err != nil {
		return domain.GRPCInvokeResult{}, err
	}

	rpc := &rpcCall{
		conn:     conn,
		method:   md,
		path:     "/" + svcName + "/" + methodName,
		resolver: newTypeResolver(files),
		body:     strings.TrimSpace(req.RequestJSON),
	}

	if rpc.body == "" {
		rpc.body = "{}"
	}

	if md.IsStreamingClient() || md.IsStreamingServer() {
		return rpc.invokeStreaming(callCtx)
	}

	return rpc.invokeUnary(callCtx)
}

func loadFiles(ctx context.Context, conn *grpc.ClientConn, protoContent string) (*protoregistry.Files, error) {
	if strings.TrimSpace(protoContent) != "" {
		return compileProtoText(ctx, protoContent)
	}

	return fetchReflectionFiles(ctx, conn)
}

func findMethod(files *protoregistry.Files, svcName, methodName, display string) (protoreflect.MethodDescriptor, error) {
	desc, err := files.FindDescriptorByName(protoreflect.FullName(svcName + "." + methodName))
	if err != nil {
		return nil, fmt.Errorf("find gRPC method %s/%s: %w", svcName, methodName, err)
	}

	md, ok := desc.(protoreflect.MethodDescriptor)
	if !ok {
		return nil, fmt.Errorf("%s is not a gRPC method", display)
	}

	return md, nil
}

// rpcCall carries what is needed to run one resolved method.
type rpcCall struct {
	conn     *grpc.ClientConn
	method   protoreflect.MethodDescriptor
	path     string
	resolver typeResolver
	body     string
}

func (r *rpcCall) invokeUnary(ctx context.Context) (domain.GRPCInvokeResult, error) {
	in, err := r.decodeMessage(r.body)
	if err != nil {
		return domain.GRPCInvokeResult{}, err
	}

	out := dynamicpb.NewMessage(r.method.Output())

	var header, trailer metadata.MD
	start := time.Now()
	invokeErr := r.conn.Invoke(ctx, r.path, in, out, grpc.Header(&header), grpc.Trailer(&trailer))
	elapsed := msSince(start)

	result := domain.GRPCInvokeResult{
		StatusCode:      status.Code(invokeErr).String(),
		ResponseHeaders: flattenMD(header, trailer),
		DurationMs:      elapsed,
	}

	if invokeErr != nil {
		result.Error = r.describeStatus(status.Convert(invokeErr))
		return result, nil
	}

	text, marshalErr := r.encodeMessage(out, true)
	if marshalErr != nil {
		// The call succeeded; do not discard the response because it cannot be rendered as JSON.
		result.ResponseJSON = prototext.Format(out)
		result.Error = "response received but cannot be rendered as JSON (shown in text format): " + marshalErr.Error()
		return result, nil
	}

	result.ResponseJSON = text

	return result, nil
}

func (r *rpcCall) decodeMessage(jsonText string) (*dynamicpb.Message, error) {
	msg := dynamicpb.NewMessage(r.method.Input())
	if err := (protojson.UnmarshalOptions{Resolver: r.resolver}).Unmarshal([]byte(jsonText), msg); err != nil {
		return nil, fmt.Errorf("marshal request JSON: %w", err)
	}

	return msg, nil
}

func (r *rpcCall) encodeMessage(msg *dynamicpb.Message, pretty bool) (string, error) {
	b, err := (protojson.MarshalOptions{EmitUnpopulated: true, Resolver: r.resolver}).Marshal(msg)
	if err != nil || !pretty {
		return string(b), err
	}

	// protojson deliberately randomises its whitespace; re-indent for stable output.
	var indented bytes.Buffer
	if err := json.Indent(&indented, b, "", "  "); err != nil {
		return string(b), nil
	}

	return indented.String(), nil
}

// describeStatus renders a gRPC error status: its message plus any google.rpc.Status details,
// resolved against the discovered types.
func (r *rpcCall) describeStatus(st *status.Status) string {
	text := st.Message()

	for _, detail := range st.Proto().GetDetails() {
		b, err := (protojson.MarshalOptions{Resolver: r.resolver}).Marshal(detail)
		if err != nil {
			text += "\ndetail (" + detail.GetTypeUrl() + "): undecodable"
			continue
		}

		text += "\ndetail: " + string(b)
	}

	return text
}

func msSince(start time.Time) float64 {
	return float64(time.Since(start).Microseconds()) / 1000.0
}

func dialGRPC(target string, useTLS, insecureTLS, proxyOff bool, proxyURL, proxyBypass string) (*grpc.ClientConn, error) {
	cleaned := strings.TrimSpace(target)
	if cleaned == "" {
		return nil, fmt.Errorf("gRPC target host:port is empty")
	}

	var creds credentials.TransportCredentials
	if useTLS {
		creds = credentials.NewTLS(&tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: insecureTLS, // #nosec G402 -- explicit user toggle
		})
	} else {
		creds = insecure.NewCredentials()
	}

	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(creds),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(maxRecvMsgBytes)),
	}

	proxyFn, err := httpx.ProxyFuncForOptions(proxyOff, proxyURL, proxyBypass)
	if err != nil {
		return nil, err
	}

	if proxyOff {
		dialOpts = append(dialOpts, grpc.WithContextDialer(func(ctx context.Context, addr string) (net.Conn, error) {
			return httpx.DialThroughProxy(ctx, nil, "tcp", addr)
		}))
	} else if proxyFn != nil {
		scheme := "http"
		if useTLS {
			scheme = "https"
		}
		dialOpts = append(dialOpts, grpc.WithContextDialer(func(ctx context.Context, addr string) (net.Conn, error) {
			targetURL := &url.URL{Scheme: scheme, Host: addr}
			pURL, resolveErr := proxyFn(targetURL)
			if resolveErr != nil {
				return nil, fmt.Errorf("resolve proxy for %s: %w", addr, resolveErr)
			}
			return httpx.DialThroughProxy(ctx, pURL, "tcp", addr)
		}))
	}

	return grpc.NewClient(cleaned, dialOpts...)
}

func compileProtoText(ctx context.Context, protoText string) (*protoregistry.Files, error) {
	compiler := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
			Accessor: func(path string) (io.ReadCloser, error) {
				if path == "service.proto" {
					return io.NopCloser(strings.NewReader(protoText)), nil
				}

				return nil, fs.ErrNotExist
			},
		}),
	}

	linked, err := compiler.Compile(ctx, "service.proto")
	if err != nil {
		return nil, fmt.Errorf("compile proto: %w", err)
	}

	fdSet := &descriptorpb.FileDescriptorSet{}
	added := make(map[string]bool)

	var addFile func(f protoreflect.FileDescriptor)
	addFile = func(f protoreflect.FileDescriptor) {
		if added[f.Path()] {
			return
		}

		added[f.Path()] = true

		imports := f.Imports()
		for i := 0; i < imports.Len(); i++ {
			addFile(imports.Get(i).FileDescriptor)
		}

		fdSet.File = append(fdSet.File, protodesc.ToFileDescriptorProto(f))
	}

	for _, f := range linked {
		addFile(f)
	}

	return protodesc.NewFiles(fdSet)
}
