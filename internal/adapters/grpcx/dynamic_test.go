package grpcx

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	refv1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const dynProto = `
syntax = "proto3";
package t;

import "google/protobuf/any.proto";
import "google/protobuf/timestamp.proto";

enum Color {
  COLOR_UNSPECIFIED = 0;
  RED = 1;
}

message Req {
  string name = 1;
  Color color = 2;
  google.protobuf.Timestamp at = 3;
  oneof pick {
    string a = 4;
    int32 b = 5;
  }
}

message Resp {
  string text = 1;
  google.protobuf.Any detail = 2;
}

service Svc {
  rpc Unary (Req) returns (Resp);
  rpc ServerStream (Req) returns (stream Resp);
  rpc ClientStream (stream Req) returns (Resp);
  rpc Bidi (stream Req) returns (stream Resp);
  rpc Fail (Req) returns (Resp);
}
`

// dynServer is a gRPC server for dynProto built from dynamic messages, with a reflection service
// of the chosen version.
type dynServer struct {
	addr  string
	files *protoregistry.Files
	stop  func()
}

func (d *dynServer) msg(name string) protoreflect.MessageDescriptor {
	desc, _ := d.files.FindDescriptorByName(protoreflect.FullName(name))
	return desc.(protoreflect.MessageDescriptor)
}

func (d *dynServer) resp(text string, req *dynamicpb.Message) *dynamicpb.Message {
	out := dynamicpb.NewMessage(d.msg("t.Resp"))
	body := `{"text":` + `"` + text + `"` + `}`
	if req != nil {
		body = `{"text":"` + text + `","detail":{"@type":"type.googleapis.com/t.Req","name":"inner"}}`
	}
	_ = protojson.UnmarshalOptions{Resolver: newTypeResolver(d.files)}.Unmarshal([]byte(body), out)

	return out
}

func startDynServer(t *testing.T, reflV1, reflV1Alpha bool) *dynServer {
	t.Helper()

	files, err := compileProtoText(context.Background(), dynProto)
	require.NoError(t, err)

	d := &dynServer{files: files}
	srv := grpc.NewServer()

	newReq := func() *dynamicpb.Message { return dynamicpb.NewMessage(d.msg("t.Req")) }

	srv.RegisterService(&grpc.ServiceDesc{
		ServiceName: "t.Svc",
		HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "Unary", Handler: func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
				in := newReq()
				if err := dec(in); err != nil {
					return nil, err
				}
				if md, ok := metadata.FromIncomingContext(ctx); ok {
					if bin := md.Get("x-trace-bin"); len(bin) > 0 {
						_ = grpc.SetHeader(ctx, metadata.Pairs("echo-bin", bin[0]))
					}
				}
				_ = grpc.SetTrailer(ctx, metadata.Pairs("t-trailer", "yes"))

				return d.resp("unary", in), nil
			}},
			{MethodName: "Fail", Handler: func(_ any, _ context.Context, _ func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
				return nil, status.Error(codes.NotFound, "nope")
			}},
		},
		Streams: []grpc.StreamDesc{
			{StreamName: "ServerStream", ServerStreams: true, Handler: func(_ any, s grpc.ServerStream) error {
				in := newReq()
				if err := s.RecvMsg(in); err != nil {
					return err
				}
				for _, text := range []string{"one", "two", "three"} {
					if err := s.SendMsg(d.resp(text, nil)); err != nil {
						return err
					}
				}

				return nil
			}},
			{StreamName: "ClientStream", ClientStreams: true, Handler: func(_ any, s grpc.ServerStream) error {
				n := 0
				for {
					if err := s.RecvMsg(newReq()); err != nil {
						if errors.Is(err, io.EOF) {
							break
						}

						return err
					}
					n++
				}

				return s.SendMsg(d.resp(strings.Repeat("m", n), nil))
			}},
			{StreamName: "Bidi", ClientStreams: true, ServerStreams: true, Handler: func(_ any, s grpc.ServerStream) error {
				for {
					in := newReq()
					if err := s.RecvMsg(in); err != nil {
						if errors.Is(err, io.EOF) {
							return nil
						}

						return err
					}
					if err := s.SendMsg(d.resp("echo", nil)); err != nil {
						return err
					}
				}
			}},
		},
	}, struct{}{})

	if reflV1 {
		refv1.RegisterServerReflectionServer(srv, &fakeReflectionV1{files: files})
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = srv.Serve(ln) }()

	d.addr = ln.Addr().String()
	d.stop = srv.Stop
	t.Cleanup(srv.Stop)

	return d
}

// fakeReflectionV1 answers reflection requests from a compiled registry (user files and imports).
type fakeReflectionV1 struct {
	refv1.UnimplementedServerReflectionServer
	files *protoregistry.Files
}

func (f *fakeReflectionV1) answer(req *refv1.ServerReflectionRequest) *refv1.ServerReflectionResponse {
	resp := &refv1.ServerReflectionResponse{OriginalRequest: req}

	switch r := req.MessageRequest.(type) {
	case *refv1.ServerReflectionRequest_ListServices:
		resp.MessageResponse = &refv1.ServerReflectionResponse_ListServicesResponse{
			ListServicesResponse: &refv1.ListServiceResponse{Service: []*refv1.ServiceResponse{{Name: "t.Svc"}}},
		}
	case *refv1.ServerReflectionRequest_FileContainingSymbol:
		resp.MessageResponse = f.fileResponse("service.proto")
	case *refv1.ServerReflectionRequest_FileByFilename:
		resp.MessageResponse = f.fileResponse(r.FileByFilename)
	}

	return resp
}

func (f *fakeReflectionV1) fileResponse(name string) *refv1.ServerReflectionResponse_FileDescriptorResponse {
	fd, err := f.files.FindFileByPath(name)
	if err != nil {
		return nil
	}

	raw, _ := proto.Marshal(protodesc.ToFileDescriptorProto(fd))

	return &refv1.ServerReflectionResponse_FileDescriptorResponse{
		FileDescriptorResponse: &refv1.FileDescriptorResponse{FileDescriptorProto: [][]byte{raw}},
	}
}

func (f *fakeReflectionV1) ServerReflectionInfo(stream refv1.ServerReflection_ServerReflectionInfoServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			return nil
		}

		resp := f.answer(req)
		if resp.MessageResponse == nil {
			resp.MessageResponse = &refv1.ServerReflectionResponse_ErrorResponse{
				ErrorResponse: &refv1.ErrorResponse{ErrorCode: int32(codes.NotFound), ErrorMessage: "not found"},
			}
		}
		if err := stream.Send(resp); err != nil {
			return err
		}
	}
}

func TestReflection_V1Preferred(t *testing.T) {
	d := startDynServer(t, true, false)

	methods, err := NewClient().DiscoverServices(context.Background(), d.addr, "", false, false)
	require.NoError(t, err)
	assert.Len(t, methods, 5)
}

func TestReflection_DisabledServerReportsError(t *testing.T) {
	d := startDynServer(t, false, false)

	_, err := NewClient().DiscoverServices(context.Background(), d.addr, "", false, false)
	require.Error(t, err)
}

func TestInvoke_UnaryAnyMetadataAndTrailers(t *testing.T) {
	d := startDynServer(t, true, false)
	bin := base64.StdEncoding.EncodeToString([]byte{0, 1, 2, 255})

	res, err := NewClient().Invoke(context.Background(), domain.GRPCInvokeRequest{
		Target:        d.addr,
		ServiceMethod: "t.Svc/Unary",
		RequestJSON:   `{"name":"x","color":"RED","at":"2020-01-01T00:00:00Z","a":"s"}`,
		Metadata:      []domain.KeyValue{{Key: "X-Trace-Bin", Value: bin, Enabled: true}},
	})
	require.NoError(t, err)

	assert.Equal(t, "OK", res.StatusCode)
	assert.Contains(t, res.ResponseJSON, `"@type": "type.googleapis.com/t.Req"`)
	assert.Contains(t, res.ResponseJSON, `"inner"`)

	kinds := map[string]string{}
	for _, kv := range res.ResponseHeaders {
		kinds[kv.Key+"="+kv.Value] = kv.Description
	}
	assert.Equal(t, "header", kinds["echo-bin="+bin], "binary header round-trips as base64")
	assert.Equal(t, "trailer", kinds["t-trailer=yes"])
}

func TestInvoke_ErrorStatusAndBadBinaryMetadata(t *testing.T) {
	d := startDynServer(t, true, false)

	res, err := NewClient().Invoke(context.Background(), domain.GRPCInvokeRequest{
		Target:        d.addr,
		ServiceMethod: "t.Svc/Fail",
		RequestJSON:   `{}`,
	})
	require.NoError(t, err)
	assert.Equal(t, "NotFound", res.StatusCode)
	assert.Equal(t, "nope", res.Error)

	_, err = NewClient().Invoke(context.Background(), domain.GRPCInvokeRequest{
		Target:        d.addr,
		ServiceMethod: "t.Svc/Unary",
		Metadata:      []domain.KeyValue{{Key: "a-bin", Value: "***", Enabled: true}},
	})
	assert.ErrorContains(t, err, "base64")
}

func TestInvoke_Streaming(t *testing.T) {
	d := startDynServer(t, true, false)
	client := NewClient()
	ctx := context.Background()

	server, err := client.Invoke(ctx, domain.GRPCInvokeRequest{Target: d.addr, ServiceMethod: "t.Svc/ServerStream", RequestJSON: `{}`})
	require.NoError(t, err)
	assert.Equal(t, "OK", server.StatusCode)
	assert.Equal(t, 3, strings.Count(server.ResponseJSON, `"text"`))
	assert.Contains(t, server.ResponseJSON, `"three"`)

	clientStream, err := client.Invoke(ctx, domain.GRPCInvokeRequest{Target: d.addr, ServiceMethod: "t.Svc/ClientStream", RequestJSON: `[{"name":"a"},{"name":"b"}]`})
	require.NoError(t, err)
	assert.Equal(t, "OK", clientStream.StatusCode)
	assert.Contains(t, clientStream.ResponseJSON, `"mm"`)

	bidi, err := client.Invoke(ctx, domain.GRPCInvokeRequest{Target: d.addr, ServiceMethod: "t.Svc/Bidi", RequestJSON: `[{"name":"a"},{"name":"b"}]`})
	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(bidi.ResponseJSON, `"echo"`))

	_, err = client.Invoke(ctx, domain.GRPCInvokeRequest{Target: d.addr, ServiceMethod: "t.Svc/ClientStream", RequestJSON: `[{"name":1}]`})
	assert.ErrorContains(t, err, "message 1")
}

// The generated sample for every method must be accepted by the method it was generated for.
func TestSampleInputIsAcceptedByProtojson(t *testing.T) {
	files, err := compileProtoText(context.Background(), dynProto)
	require.NoError(t, err)

	d := &dynServer{files: files}
	sample := buildSampleInputJSON(d.msg("t.Req"))

	assert.Contains(t, sample, "COLOR_UNSPECIFIED")
	assert.Contains(t, sample, "1970-01-01T00:00:00Z")
	assert.NotContains(t, sample, `"b"`, "only the first member of a oneof is emitted")

	msg := dynamicpb.NewMessage(d.msg("t.Req"))
	require.NoError(t, protojson.Unmarshal([]byte(sample), msg))
}

func TestFileDescriptorOrderIsDeterministic(t *testing.T) {
	f := &reflectionFetcher{files: map[string]*descriptorpb.FileDescriptorProto{
		"b.proto": {Name: proto.String("b.proto")},
		"a.proto": {Name: proto.String("a.proto")},
	}}

	assert.Equal(t, []string{"a.proto", "b.proto"}, f.sortedNames())
}
