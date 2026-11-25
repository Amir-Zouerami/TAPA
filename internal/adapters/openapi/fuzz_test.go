package openapi_test

import (
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/openapi"
)

func FuzzParseSpec(f *testing.F) {
	f.Add(`{"openapi":"3.0.0","info":{"title":"t","version":"1"},"paths":{"/a/{id}":{"get":{"parameters":[{"name":"id","in":"path","required":true}],"responses":{"200":{"description":"ok"}}}}}}`)
	f.Add("openapi: 3.1.0\ninfo: {title: t, version: '1'}\npaths:\n  /x:\n    post:\n      requestBody:\n        content:\n          application/json:\n            schema: {$ref: '#/components/schemas/A'}\ncomponents:\n  schemas:\n    A: {type: object, properties: {a: {$ref: '#/components/schemas/A'}}}\n")
	f.Add(`{"openapi":"3.0.0","paths":{"/a":{"$ref":"#/paths/~1a"}}}`)

	f.Fuzz(func(_ *testing.T, raw string) { _, _, _, _, _ = openapi.ParseSpec([]byte(raw), "fuzz") })
}
