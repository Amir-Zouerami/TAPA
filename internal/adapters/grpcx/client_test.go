package grpcx_test

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/grpcx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const sampleEchoProto = `
syntax = "proto3";
package testecho;

service EchoService {
  rpc Echo (EchoReq) returns (EchoResp);
}

message NestedMeta {
  int32 attempt = 1;
}

message EchoReq {
  string message = 1;
  NestedMeta meta = 2;
  repeated string tags = 3;
}

message EchoResp {
  string reply = 1;
}
`

func TestClient_ProtoCompileAndDiscover(t *testing.T) {
	client := grpcx.NewClient()
	methods, err := client.DiscoverServices(context.Background(), "", sampleEchoProto, false, false)
	require.NoError(t, err)
	require.Len(t, methods, 1)
	assert.Equal(t, "testecho.EchoService/Echo", methods[0].FullMethod)
	assert.Contains(t, methods[0].SampleInputJSON, `"message"`)
	assert.Contains(t, methods[0].SampleInputJSON, `"attempt"`)
	assert.Contains(t, methods[0].SampleInputJSON, `"tags": [`)
}

type echoServer interface{}

func TestClient_ReflectionAndInvoke(t *testing.T) {
	// Register testwrap.proto in GlobalFiles so grpc/reflection serves its descriptor
	if _, err := protoregistry.GlobalFiles.FindFileByPath("testwrap.proto"); err != nil {
		pkg := "testwrap"
		syntax := "proto3"
		fd, fdErr := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
			Name:       strPtr("testwrap.proto"),
			Package:    &pkg,
			Syntax:     &syntax,
			Dependency: []string{"google/protobuf/wrappers.proto"},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: strPtr("WrapService"),
				Method: []*descriptorpb.MethodDescriptorProto{{
					Name:       strPtr("Ping"),
					InputType:  strPtr(".google.protobuf.StringValue"),
					OutputType: strPtr(".google.protobuf.StringValue"),
				}},
			}},
		}, protoregistry.GlobalFiles)
		require.NoError(t, fdErr)
		require.NoError(t, protoregistry.GlobalFiles.RegisterFile(fd))
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	srv := grpc.NewServer()
	srv.RegisterService(&grpc.ServiceDesc{
		ServiceName: "testwrap.WrapService",
		HandlerType: (*echoServer)(nil),
		Metadata:    "testwrap.proto",
		Methods: []grpc.MethodDesc{
			{
				MethodName: "Ping",
				Handler: func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
					var req wrapperspb.StringValue
					if err := dec(&req); err != nil {
						return nil, err
					}
					return wrapperspb.String("pong:" + req.Value), nil
				},
			},
		},
	}, struct{}{})
	reflection.Register(srv)
	go func() { _ = srv.Serve(ln) }()
	defer srv.Stop()

	client := grpcx.NewClient()
	protoWithWrapper := `
syntax = "proto3";
package testwrap;
import "google/protobuf/wrappers.proto";
service WrapService {
  rpc Ping (google.protobuf.StringValue) returns (google.protobuf.StringValue);
}
`
	methods, err := client.DiscoverServices(context.Background(), ln.Addr().String(), "", false, false)
	require.NoError(t, err)
	assert.NotEmpty(t, methods)

	res, err := client.InvokeUnary(context.Background(), domain.GRPCInvokeRequest{
		Target:        ln.Addr().String(),
		ProtoContent:  "", // Test live server reflection end-to-end
		ServiceMethod: "testwrap.WrapService/Ping",
		RequestJSON:   `"hello"`,
	})
	require.NoError(t, err)
	assert.Equal(t, "OK", res.StatusCode)
	assert.Empty(t, res.Error)
	assert.Contains(t, res.ResponseJSON, "pong:hello")

	// Also verify proto compilation with standard wrapper imports
	res2, err := client.InvokeUnary(context.Background(), domain.GRPCInvokeRequest{
		Target:        ln.Addr().String(),
		ProtoContent:  protoWithWrapper,
		ServiceMethod: "testwrap.WrapService/Ping",
		RequestJSON:   `"via-proto"`,
	})
	require.NoError(t, err)
	assert.Equal(t, "OK", res2.StatusCode)
	assert.Contains(t, res2.ResponseJSON, "pong:via-proto")
}

func strPtr(s string) *string { return &s }
