package grpcx

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/dynamicpb"
)

// typeResolver resolves message and extension types for protojson (google.protobuf.Any payloads,
// extensions). Types discovered from the server or .proto source win; types compiled into TAPA
// are the fallback.
type typeResolver struct {
	dynamic *dynamicpb.Types
}

func newTypeResolver(files *protoregistry.Files) typeResolver {
	return typeResolver{dynamic: dynamicpb.NewTypes(files)}
}

func (r typeResolver) FindMessageByName(name protoreflect.FullName) (protoreflect.MessageType, error) {
	if mt, err := r.dynamic.FindMessageByName(name); err == nil {
		return mt, nil
	}

	return protoregistry.GlobalTypes.FindMessageByName(name)
}

func (r typeResolver) FindMessageByURL(url string) (protoreflect.MessageType, error) {
	if mt, err := r.dynamic.FindMessageByURL(url); err == nil {
		return mt, nil
	}

	return protoregistry.GlobalTypes.FindMessageByURL(url)
}

func (r typeResolver) FindExtensionByName(name protoreflect.FullName) (protoreflect.ExtensionType, error) {
	if xt, err := r.dynamic.FindExtensionByName(name); err == nil {
		return xt, nil
	}

	return protoregistry.GlobalTypes.FindExtensionByName(name)
}

func (r typeResolver) FindExtensionByNumber(message protoreflect.FullName, field protoreflect.FieldNumber) (protoreflect.ExtensionType, error) {
	if xt, err := r.dynamic.FindExtensionByNumber(message, field); err == nil {
		return xt, nil
	}

	return protoregistry.GlobalTypes.FindExtensionByNumber(message, field)
}
