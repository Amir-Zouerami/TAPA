package grpcx

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"

	"google.golang.org/grpc/metadata"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// buildOutgoingMetadata converts the enabled request rows into gRPC metadata. Values of "-bin"
// keys are entered as base64 (the way they are shown in responses) and sent as raw bytes; grpc-go
// then base64-encodes them on the wire.
func buildOutgoingMetadata(rows []domain.KeyValue) (metadata.MD, error) {
	md := metadata.MD{}

	for _, kv := range rows {
		key := strings.ToLower(strings.TrimSpace(kv.Key))
		if !kv.Enabled || key == "" {
			continue
		}

		value := kv.Value
		if strings.HasSuffix(key, "-bin") {
			raw, err := decodeBase64(value)
			if err != nil {
				return nil, fmt.Errorf("metadata %q must be base64 (binary header): %w", key, err)
			}

			value = string(raw)
		}

		md.Append(key, value)
	}

	return md, nil
}

func decodeBase64(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil {
		return raw, nil
	}

	return base64.RawStdEncoding.DecodeString(s)
}

// flattenMD lists response headers followed by trailers; each row's Description says which it is.
// Binary ("-bin") values are shown as base64.
func flattenMD(header, trailer metadata.MD) []domain.KeyValue {
	out := make([]domain.KeyValue, 0, len(header)+len(trailer))

	for _, group := range []struct {
		kind string
		md   metadata.MD
	}{{"header", header}, {"trailer", trailer}} {
		for _, key := range sortedKeys(group.md) {
			for _, v := range group.md[key] {
				if strings.HasSuffix(key, "-bin") {
					v = base64.StdEncoding.EncodeToString([]byte(v))
				}

				out = append(out, domain.KeyValue{
					ID:          fmt.Sprintf("gmd-%d", len(out)),
					Key:         key,
					Value:       v,
					Enabled:     true,
					Description: group.kind,
				})
			}
		}
	}

	return out
}

func sortedKeys(md metadata.MD) []string {
	keys := make([]string, 0, len(md))
	for k := range md {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}
