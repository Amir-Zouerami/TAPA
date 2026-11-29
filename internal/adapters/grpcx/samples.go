package grpcx

import (
	"encoding/json"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// maxSampleDepth bounds recursion into nested (and self-referential) message types.
const maxSampleDepth = 2

// buildSampleInputJSON renders a request body that protojson accepts for the given message type.
func buildSampleInputJSON(md protoreflect.MessageDescriptor) string {
	b, _ := json.MarshalIndent(sampleMessage(md, 0), "", "  ")
	return string(b)
}

// sampleMessage returns the JSON-mapped sample of a message: an object for ordinary messages, but
// a scalar or array for well-known types whose JSON form is not an object.
func sampleMessage(md protoreflect.MessageDescriptor, depth int) any {
	if wkt, ok := wellKnownSample(md.FullName()); ok {
		return wkt
	}

	sample := make(map[string]any)
	if depth > maxSampleDepth {
		return sample
	}

	usedOneofs := make(map[protoreflect.Name]bool)
	fields := md.Fields()

	for i := 0; i < fields.Len(); i++ {
		f := fields.Get(i)

		// protojson rejects a oneof that is set more than once, so only the first member is shown.
		if oneof := f.ContainingOneof(); oneof != nil && !oneof.IsSynthetic() {
			if usedOneofs[oneof.Name()] {
				continue
			}

			usedOneofs[oneof.Name()] = true
		}

		sample[f.JSONName()] = sampleField(f, depth)
	}

	return sample
}

func sampleField(f protoreflect.FieldDescriptor, depth int) any {
	if f.IsMap() {
		return map[string]any{}
	}

	val := sampleValue(f, depth)
	if f.IsList() {
		return []any{val}
	}

	return val
}

func sampleValue(f protoreflect.FieldDescriptor, depth int) any {
	switch f.Kind() {
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind,
		protoreflect.FloatKind, protoreflect.DoubleKind:
		return 0
	case protoreflect.BoolKind:
		return false
	case protoreflect.EnumKind:
		// protojson rejects the empty string; the first declared value is always valid.
		values := f.Enum().Values()
		if values.Len() == 0 {
			return 0
		}

		return string(values.Get(0).Name())
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return sampleMessage(f.Message(), depth+1)
	default:
		return ""
	}
}

// wellKnownSample returns the JSON mapping sample of protobuf well-known types.
func wellKnownSample(name protoreflect.FullName) (any, bool) {
	switch name {
	case "google.protobuf.Timestamp":
		return "1970-01-01T00:00:00Z", true
	case "google.protobuf.Duration":
		return "0s", true
	case "google.protobuf.FieldMask":
		return "", true
	case "google.protobuf.Struct", "google.protobuf.Empty":
		return map[string]any{}, true
	case "google.protobuf.Value":
		return nil, true
	case "google.protobuf.ListValue":
		return []any{}, true
	case "google.protobuf.Any":
		return map[string]any{"@type": "type.googleapis.com/google.protobuf.Empty"}, true
	case "google.protobuf.DoubleValue", "google.protobuf.FloatValue",
		"google.protobuf.Int32Value", "google.protobuf.UInt32Value":
		return 0, true
	case "google.protobuf.Int64Value", "google.protobuf.UInt64Value":
		return "0", true
	case "google.protobuf.BoolValue":
		return false, true
	case "google.protobuf.StringValue", "google.protobuf.BytesValue":
		return "", true
	}

	return nil, false
}
