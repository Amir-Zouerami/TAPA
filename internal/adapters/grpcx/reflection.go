package grpcx

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"google.golang.org/grpc"
	refv1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// reflectionStream is one open ServerReflectionInfo stream, expressed with the v1 message types.
type reflectionStream interface {
	Send(*refv1.ServerReflectionRequest) error
	Recv() (*refv1.ServerReflectionResponse, error)
	CloseSend() error
}

type openReflection func(ctx context.Context, conn *grpc.ClientConn) (reflectionStream, error)

func openV1(ctx context.Context, conn *grpc.ClientConn) (reflectionStream, error) {
	return refv1.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
}

// fetchReflectionFiles resolves every non-reflection service of the server into a descriptor
// registry using the standard gRPC reflection v1 service.
func fetchReflectionFiles(ctx context.Context, conn *grpc.ClientConn) (*protoregistry.Files, error) {
	return fetchVia(ctx, conn, openV1)
}

func fetchVia(ctx context.Context, conn *grpc.ClientConn, open openReflection) (*protoregistry.Files, error) {
	stream, err := open(ctx, conn)
	if err != nil {
		return nil, fmt.Errorf("open gRPC reflection stream: %w", err)
	}

	defer func() { _ = stream.CloseSend() }()

	f := &reflectionFetcher{stream: stream, files: make(map[string]*descriptorpb.FileDescriptorProto)}

	services, err := f.listServices()
	if err != nil {
		return nil, err
	}

	if len(services) == 0 {
		return nil, errors.New("the server exposes no gRPC services through reflection")
	}

	for _, svc := range services {
		f.loadSymbol(svc)
		if f.fatal != nil {
			return nil, f.fatal
		}
	}

	if len(f.files) == 0 {
		return nil, fmt.Errorf("reflection returned no descriptors: %s", strings.Join(f.problems, "; "))
	}

	f.loadDependencies()
	if f.fatal != nil {
		return nil, f.fatal
	}

	return f.build()
}

// reflectionFetcher accumulates file descriptors over one reflection stream. Per-symbol failures
// are collected in problems and surfaced if the final registry cannot be built; a broken stream
// is stored in fatal.
type reflectionFetcher struct {
	stream   reflectionStream
	files    map[string]*descriptorpb.FileDescriptorProto
	problems []string
	fatal    error
}

func (f *reflectionFetcher) roundTrip(req *refv1.ServerReflectionRequest) (*refv1.ServerReflectionResponse, error) {
	if err := f.stream.Send(req); err != nil {
		return nil, fmt.Errorf("reflection request: %w", err)
	}

	resp, err := f.stream.Recv()
	if err != nil {
		return nil, fmt.Errorf("reflection response: %w", err)
	}

	return resp, nil
}

func (f *reflectionFetcher) listServices() ([]string, error) {
	resp, err := f.roundTrip(&refv1.ServerReflectionRequest{
		MessageRequest: &refv1.ServerReflectionRequest_ListServices{ListServices: ""},
	})
	if err != nil {
		return nil, fmt.Errorf("reflection list services: %w", err)
	}

	if errResp := resp.GetErrorResponse(); errResp != nil {
		return nil, fmt.Errorf("reflection error: %s", errResp.ErrorMessage)
	}

	var names []string
	for _, s := range resp.GetListServicesResponse().GetService() {
		if !strings.HasPrefix(s.Name, "grpc.reflection.") {
			names = append(names, s.Name)
		}
	}

	return names, nil
}

func (f *reflectionFetcher) loadSymbol(symbol string) {
	f.load(
		&refv1.ServerReflectionRequest{
			MessageRequest: &refv1.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: symbol},
		},
		"symbol "+symbol,
	)
}

func (f *reflectionFetcher) loadFile(name string) bool {
	return f.load(
		&refv1.ServerReflectionRequest{
			MessageRequest: &refv1.ServerReflectionRequest_FileByFilename{FileByFilename: name},
		},
		"file "+name,
	)
}

// load sends one request and stores the descriptors in the answer. It reports whether the server
// delivered any.
func (f *reflectionFetcher) load(req *refv1.ServerReflectionRequest, what string) bool {
	resp, err := f.roundTrip(req)
	if err != nil {
		f.fatal = err
		return false
	}

	if errResp := resp.GetErrorResponse(); errResp != nil {
		f.problems = append(f.problems, fmt.Sprintf("%s: %s", what, errResp.ErrorMessage))
		return false
	}

	fdr := resp.GetFileDescriptorResponse()
	if fdr == nil {
		f.problems = append(f.problems, what+": empty reply")
		return false
	}

	for _, raw := range fdr.FileDescriptorProto {
		var fdp descriptorpb.FileDescriptorProto
		if err := proto.Unmarshal(raw, &fdp); err != nil {
			f.problems = append(f.problems, fmt.Sprintf("%s: undecodable descriptor: %v", what, err))
			continue
		}

		if _, seen := f.files[fdp.GetName()]; !seen {
			f.files[fdp.GetName()] = &fdp
		}
	}

	return true
}

// loadDependencies fetches imports the server did not already send. Files the server cannot
// provide fall back to the descriptors compiled into TAPA (for example well-known types).
func (f *reflectionFetcher) loadDependencies() {
	queue := f.sortedNames()

	for len(queue) > 0 && f.fatal == nil {
		cur := queue[0]
		queue = queue[1:]

		for _, dep := range f.files[cur].Dependency {
			if _, have := f.files[dep]; have {
				continue
			}

			known := f.nameSet()
			if f.loadFile(dep) {
				queue = append(queue, f.namesNotIn(known)...)
				continue
			}

			if f.fatal != nil {
				return
			}

			if gf, err := protoregistry.GlobalFiles.FindFileByPath(dep); err == nil {
				f.files[dep] = protodesc.ToFileDescriptorProto(gf)
				queue = append(queue, dep)
			}
		}
	}
}

func (f *reflectionFetcher) nameSet() map[string]bool {
	set := make(map[string]bool, len(f.files))
	for name := range f.files {
		set[name] = true
	}

	return set
}

func (f *reflectionFetcher) namesNotIn(known map[string]bool) []string {
	var added []string
	for _, name := range f.sortedNames() {
		if !known[name] {
			added = append(added, name)
		}
	}

	return added
}

func (f *reflectionFetcher) sortedNames() []string {
	names := make([]string, 0, len(f.files))
	for name := range f.files {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

// build emits the collected files dependencies-first and links them into a registry.
func (f *reflectionFetcher) build() (*protoregistry.Files, error) {
	fdSet := &descriptorpb.FileDescriptorSet{}
	emitted := make(map[string]bool, len(f.files))

	var emit func(name string)
	emit = func(name string) {
		fdp, ok := f.files[name]
		if !ok || emitted[name] {
			return
		}

		emitted[name] = true
		for _, dep := range fdp.Dependency {
			emit(dep)
		}

		fdSet.File = append(fdSet.File, fdp)
	}

	for _, name := range f.sortedNames() {
		emit(name)
	}

	files, err := protodesc.NewFiles(fdSet)
	if err != nil {
		if len(f.problems) > 0 {
			return nil, fmt.Errorf("link reflection descriptors: %w (reflection problems: %s)", err, strings.Join(f.problems, "; "))
		}

		return nil, fmt.Errorf("link reflection descriptors: %w", err)
	}

	return files, nil
}
