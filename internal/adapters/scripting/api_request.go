package scripting

import (
	"net/url"
	"strings"

	"github.com/dop251/goja"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const maxScriptBodyBytes = 8 << 20

// requestState is the pre-request script's private working copy of the outgoing request. The VM
// goroutine owns it until the run finishes; only then is it read back.
type requestState struct {
	req domain.Request
}

func cloneRequestForScript(req domain.Request) domain.Request {
	req.Headers = append([]domain.KeyValue(nil), req.Headers...)
	req.QueryParams = append([]domain.KeyValue(nil), req.QueryParams...)
	req.FormData = append([]domain.MultipartField(nil), req.FormData...)

	return req
}

// validHeaderName accepts RFC 9110 token characters only.
func validHeaderName(name string) bool {
	if name == "" {
		return false
	}

	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("!#$%&'*+-.^_`|~", r):
		default:
			return false
		}
	}

	return true
}

// bindRequestAPI adds Tapa.request: read access to the request and setters that rewrite it before
// it is sent. Values may contain {{variables}}; they are resolved after the script ends.
func bindRequestAPI(vm *goja.Runtime, tapaObj *goja.Object, st *requestState) {
	f := scriptFuncs{vm: vm}
	obj := vm.NewObject()

	getter := func(read func() any) goja.Value { return vm.ToValue(func() any { return read() }) }

	readOnly := map[string]func() any{
		"method": func() any { return string(st.req.Method) },
		"url":    func() any { return st.req.URL },
		"body":   func() any { return st.req.Body },
		"headers": func() any {
			out := make(map[string]string, len(st.req.Headers))
			for _, h := range st.req.Headers {
				if h.Enabled && h.Key != "" {
					out[strings.ToLower(h.Key)] = h.Value
				}
			}

			return out
		},
	}

	for name, read := range readOnly {
		_ = obj.DefineAccessorProperty(name, getter(read), nil, goja.FLAG_FALSE, goja.FLAG_TRUE)
	}

	_ = obj.Set("getHeader", func(call goja.FunctionCall) goja.Value {
		want := strings.ToLower(f.str(call, 0, "name"))

		for i := len(st.req.Headers) - 1; i >= 0; i-- {
			if h := st.req.Headers[i]; h.Enabled && strings.ToLower(h.Key) == want {
				return vm.ToValue(h.Value)
			}
		}

		return goja.Undefined()
	})

	_ = obj.Set("setHeader", func(call goja.FunctionCall) goja.Value {
		name, value := f.str(call, 0, "name"), f.str(call, 1, "value")
		if !validHeaderName(name) {
			f.fail("invalid header name %q", name)
		}

		if strings.ContainsAny(value, "\r\n") {
			f.fail("header values must not contain line breaks")
		}

		removeHeader(&st.req, name)
		st.req.Headers = append(st.req.Headers, domain.KeyValue{
			ID: domain.NewID("hd-"), Key: name, Value: value, Enabled: true,
		})

		return goja.Undefined()
	})

	_ = obj.Set("removeHeader", func(call goja.FunctionCall) goja.Value {
		removeHeader(&st.req, f.str(call, 0, "name"))

		return goja.Undefined()
	})

	_ = obj.Set("setUrl", func(call goja.FunctionCall) goja.Value {
		raw := strings.TrimSpace(f.str(call, 0, "url"))
		if raw == "" {
			f.fail("url must not be empty")
		}

		st.req.URL = raw

		return goja.Undefined()
	})

	_ = obj.Set("setMethod", func(call goja.FunctionCall) goja.Value {
		m := strings.ToUpper(strings.TrimSpace(f.str(call, 0, "method")))
		if !validHeaderName(m) {
			f.fail("invalid HTTP method %q", m)
		}

		st.req.Method = domain.HTTPMethod(m)

		return goja.Undefined()
	})

	_ = obj.Set("setBody", func(call goja.FunctionCall) goja.Value {
		body := call.Argument(0)
		if goja.IsUndefined(body) || goja.IsNull(body) {
			f.fail("body is required")
		}

		text := body.String()
		if len(text) > maxScriptBodyBytes {
			f.fail("body is too large (limit %d bytes)", maxScriptBodyBytes)
		}

		// Text bodies keep their format; anything else becomes a raw text body.
		switch st.req.BodyFormat {
		case domain.BodyJSON, domain.BodyXML, domain.BodyRaw:
		default:
			st.req.BodyFormat = domain.BodyRaw
		}

		st.req.Body = text

		return goja.Undefined()
	})

	_ = obj.Set("setQueryParam", func(call goja.FunctionCall) goja.Value {
		name, value := f.str(call, 0, "name"), f.str(call, 1, "value")

		removeQuery(&st.req, name)
		st.req.QueryParams = append(st.req.QueryParams, domain.KeyValue{
			ID: domain.NewID("qp-"), Key: name, Value: value, Enabled: true,
		})

		return goja.Undefined()
	})

	_ = obj.Set("removeQueryParam", func(call goja.FunctionCall) goja.Value {
		removeQuery(&st.req, f.str(call, 0, "name"))

		return goja.Undefined()
	})

	// queryString(): the current query parameters as an encoded string, handy for signing.
	_ = obj.Set("queryString", func(goja.FunctionCall) goja.Value {
		values := url.Values{}
		for _, q := range st.req.QueryParams {
			if q.Enabled && q.Key != "" {
				values.Add(q.Key, q.Value)
			}
		}

		return vm.ToValue(values.Encode())
	})

	_ = tapaObj.Set("request", obj)
}

func removeHeader(req *domain.Request, name string) {
	kept := req.Headers[:0:0]

	for _, h := range req.Headers {
		if !strings.EqualFold(h.Key, name) {
			kept = append(kept, h)
		}
	}

	req.Headers = kept
}

func removeQuery(req *domain.Request, name string) {
	kept := req.QueryParams[:0:0]

	for _, q := range req.QueryParams {
		if q.Key != name {
			kept = append(kept, q)
		}
	}

	req.QueryParams = kept
}
