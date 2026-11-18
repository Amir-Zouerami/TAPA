package scripting

import (
	"context"
	"fmt"
	"strings"

	"github.com/dop251/goja"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// maxScriptSends bounds how many requests one script run may send.
const maxScriptSends = 10

// maxScriptRequestBody bounds the body a script may send.
const maxScriptRequestBody = 2 << 20

// bindSendAPI adds Tapa.sendRequest({url, method, headers, body}), a blocking request made through
// the same executor as the app (proxy, cookies, TLS settings). It returns the response object
// (status, statusText, headers, body, time, json(), text()) and throws on a transport error.
func bindSendAPI(ctx context.Context, vm *goja.Runtime, tapaObj *goja.Object, exec ports.RequestExecutor) {
	sent := 0

	_ = tapaObj.Set("sendRequest", func(call goja.FunctionCall) goja.Value {
		if exec == nil {
			panic(vm.NewGoError(fmt.Errorf("sendRequest is not available in this runner")))
		}

		if sent >= maxScriptSends {
			panic(vm.NewGoError(fmt.Errorf("a script may send at most %d requests", maxScriptSends)))
		}

		sent++

		opts, _ := call.Argument(0).Export().(map[string]any)
		rawURL, _ := opts["url"].(string)
		if strings.TrimSpace(rawURL) == "" {
			panic(vm.NewGoError(fmt.Errorf("sendRequest needs a url")))
		}

		method := strings.ToUpper(strings.TrimSpace(stringOr(opts["method"], "GET")))
		body := stringOr(opts["body"], "")

		if len(body) > maxScriptRequestBody {
			panic(vm.NewGoError(fmt.Errorf("request body is larger than %d bytes", maxScriptRequestBody)))
		}

		var headers []domain.KeyValue
		if raw, ok := opts["headers"].(map[string]any); ok {
			for name, value := range raw {
				if !validHeaderName(name) {
					panic(vm.NewGoError(fmt.Errorf("invalid header name %q", name)))
				}

				headers = append(headers, domain.KeyValue{ID: domain.NewID("hd-"), Key: name, Value: fmt.Sprint(value), Enabled: true})
			}
		}

		bodyFormat := domain.BodyNone
		if body != "" {
			bodyFormat = domain.BodyRaw
		}

		res, err := exec.Execute(ctx, domain.Request{
			ID:              domain.NewID("script-"),
			Name:            "Script request",
			Method:          domain.HTTPMethod(method),
			URL:             rawURL,
			Headers:         headers,
			BodyFormat:      bodyFormat,
			Body:            body,
			FollowRedirects: true,
			MaxRedirects:    10,
			VerifySSL:       true,
			AutoEncodeURL:   true,
		}, domain.VariableScope{})
		if err != nil {
			panic(vm.NewGoError(err))
		}

		return newResponseObject(vm, snapshotResponse(res))
	})
}

func stringOr(v any, fallback string) string {
	if s, ok := v.(string); ok {
		return s
	}

	return fallback
}
