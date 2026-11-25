package importers_test

import (
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/importers"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// The fuzz targets assert one property: untrusted input never panics. Run for longer with
// `go test -fuzz=FuzzParseCURL -fuzztime=1m ./internal/adapters/importers`.

func FuzzParseCURL(f *testing.F) {
	for _, seed := range []string{
		`curl -X POST https://x.test -H 'A: b' -d '{"a":1}'`,
		`curl $'https://x.test' --data-raw $'a\nb\x41é'`,
		`curl -sSLk -XPUT --url https://x.test -u a:b --json '{}'`,
		`curl 'https://x.test' \
  -H 'a: b'`,
		`curl $'unterminated`, `curl "`, `curl -`, `curl --`,
	} {
		f.Add(seed)
	}

	f.Fuzz(func(_ *testing.T, cmd string) { _, _ = importers.ParseCURL(cmd) })
}

func FuzzParsePostman(f *testing.F) {
	f.Add(`{"info":{"name":"x"},"item":[{"name":"r","request":{"method":"GET","url":"http://x"}}]}`)
	f.Add(`{"item":[{"item":[{"request":"http://y"}]}],"auth":{"type":"bearer","bearer":[{"key":"token","value":1}]}}`)
	f.Add(`{"item":[{"request":{"url":{"host":["a","b"],"path":[{"type":"x"}],"query":[null]},"body":{"mode":"formdata","formdata":[{"src":[1,2]}]}}}]}`)

	f.Fuzz(func(_ *testing.T, raw string) { _, _, _, _ = importers.ParsePostmanV21([]byte(raw)) })
}

func FuzzParseInsomnia(f *testing.F) {
	f.Add(`{"resources":[{"_id":"w","_type":"workspace","name":"n"},{"_id":"r","_type":"request","parentId":"w","url":"http://x","body":{"mimeType":"application/graphql","text":"{"}}]}`)
	f.Add(`{"resources":[{"_type":"environment","data":{"a":1,"b":{"c":2}}}]}`)

	f.Fuzz(func(_ *testing.T, raw string) { _, _, _, _ = importers.ParseInsomniaV4([]byte(raw)) })
}

func FuzzParseHARAndBruno(f *testing.F) {
	f.Add(`{"log":{"entries":[{"request":{"method":"GET","url":"http://x","headers":[{"name":"a","value":"b"}],"postData":{"text":"x"}}}]}}`)
	f.Add("meta {\n  name: x\n}\nget {\n  url: http://x\n}\nbody:json {\n  {\n}\n")

	f.Fuzz(func(_ *testing.T, raw string) {
		_, _, _ = importers.ParseHAR([]byte(raw))
		_, _ = importers.ParseBruno(raw, "x.bru")
		_ = importers.ParseDotEnv(raw)
	})
}

func FuzzScrubbers(f *testing.F) {
	f.Add("https://u:p@h/x?api_key=1&a=b#f", `{"password":"x","n":[{"token":"y"}]}`, "a=1&password=2")
	f.Add("://@?&=#", `[[[[[[`, "&&==")

	f.Fuzz(func(_ *testing.T, url, jsonBody, form string) {
		_ = redact.ScrubURL(url)
		_ = redact.ScrubResponseBody(jsonBody)
		_ = redact.ScrubRequestSecrets(domain.Request{URL: url, Body: jsonBody, BodyFormat: domain.BodyJSON, ProxyURL: url})
		_ = redact.ScrubRequestSecrets(domain.Request{Body: form, BodyFormat: domain.BodyURLEncoded})
	})
}
