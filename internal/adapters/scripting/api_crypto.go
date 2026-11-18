package scripting

import (
	"crypto/hmac"
	"crypto/md5" // #nosec G501 -- exposed to scripts because legacy APIs still sign with MD5
	cryptorand "crypto/rand"
	"crypto/sha1" // #nosec G505 -- same reason as md5
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"math/big"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dop251/goja"
	"github.com/google/uuid"
)

const (
	maxRandomBytes = 1024
	maxCryptoInput = 8 << 20 // bound hashing work done in one uninterruptible native call
)

// hashFactory maps an algorithm name to its constructor.
func hashFactory(alg string) (func() hash.Hash, bool) {
	switch strings.ToLower(strings.ReplaceAll(alg, "-", "")) {
	case "md5":
		return md5.New, true
	case "sha1":
		return sha1.New, true
	case "sha256":
		return sha256.New, true
	case "sha384":
		return sha512.New384, true
	case "sha512":
		return sha512.New, true
	}

	return nil, false
}

// encodeBytes renders raw bytes as hex (default), base64 or base64url.
func encodeBytes(b []byte, enc string) (string, error) {
	switch strings.ToLower(enc) {
	case "", "hex":
		return hex.EncodeToString(b), nil
	case "base64":
		return base64.StdEncoding.EncodeToString(b), nil
	case "base64url":
		return base64.RawURLEncoding.EncodeToString(b), nil
	}

	return "", fmt.Errorf("unknown encoding %q (use hex, base64 or base64url)", enc)
}

// scriptFuncs wraps Go functions so any failure becomes a catchable JavaScript TypeError.
type scriptFuncs struct{ vm *goja.Runtime }

func (s scriptFuncs) fail(format string, args ...any) {
	panic(s.vm.NewTypeError(fmt.Sprintf(format, args...)))
}

func (s scriptFuncs) str(call goja.FunctionCall, i int, name string) string {
	v := call.Argument(i)
	if goja.IsUndefined(v) || goja.IsNull(v) {
		s.fail("%s is required", name)
	}

	out := v.String()
	if len(out) > maxCryptoInput {
		s.fail("%s is too large (limit %d bytes)", name, maxCryptoInput)
	}

	return out
}

func (s scriptFuncs) optStr(call goja.FunctionCall, i int, fallback string) string {
	v := call.Argument(i)
	if goja.IsUndefined(v) || goja.IsNull(v) {
		return fallback
	}

	return v.String()
}

// bindCryptoAPI adds Tapa.crypto: hashes, HMAC, random values, UUIDs and HS256/384/512 JWTs.
func bindCryptoAPI(vm *goja.Runtime, tapaObj *goja.Object) {
	f := scriptFuncs{vm: vm}
	c := vm.NewObject()

	hashFn := func(alg string) func(goja.FunctionCall) goja.Value {
		return func(call goja.FunctionCall) goja.Value {
			newHash, _ := hashFactory(alg)
			h := newHash()
			h.Write([]byte(f.str(call, 0, "data")))

			out, err := encodeBytes(h.Sum(nil), f.optStr(call, 1, "hex"))
			if err != nil {
				f.fail("%s", err.Error())
			}

			return vm.ToValue(out)
		}
	}

	for _, alg := range []string{"md5", "sha1", "sha256", "sha384", "sha512"} {
		_ = c.Set(alg, hashFn(alg))
	}

	// hash(alg, data, encoding?) for callers that pick the algorithm dynamically.
	_ = c.Set("hash", func(call goja.FunctionCall) goja.Value {
		alg := f.str(call, 0, "algorithm")
		if _, ok := hashFactory(alg); !ok {
			f.fail("unsupported hash algorithm %q", alg)
		}

		return hashFn(alg)(goja.FunctionCall{Arguments: call.Arguments[1:]})
	})

	// hmac(alg, key, data, encoding?)
	_ = c.Set("hmac", func(call goja.FunctionCall) goja.Value {
		alg := f.str(call, 0, "algorithm")

		newHash, ok := hashFactory(alg)
		if !ok {
			f.fail("unsupported HMAC algorithm %q", alg)
		}

		mac := hmac.New(newHash, []byte(f.str(call, 1, "key")))
		mac.Write([]byte(f.str(call, 2, "data")))

		out, err := encodeBytes(mac.Sum(nil), f.optStr(call, 3, "hex"))
		if err != nil {
			f.fail("%s", err.Error())
		}

		return vm.ToValue(out)
	})

	_ = c.Set("randomBytes", func(call goja.FunctionCall) goja.Value {
		n := int(call.Argument(0).ToInteger())
		if n < 1 || n > maxRandomBytes {
			f.fail("randomBytes size must be between 1 and %d", maxRandomBytes)
		}

		buf := make([]byte, n)
		if _, err := cryptorand.Read(buf); err != nil {
			f.fail("random source unavailable")
		}

		out, err := encodeBytes(buf, f.optStr(call, 1, "hex"))
		if err != nil {
			f.fail("%s", err.Error())
		}

		return vm.ToValue(out)
	})

	_ = c.Set("uuid", func(goja.FunctionCall) goja.Value { return vm.ToValue(uuid.NewString()) })

	_ = c.Set("randomInt", func(call goja.FunctionCall) goja.Value {
		lo, hi := call.Argument(0).ToInteger(), call.Argument(1).ToInteger()
		if hi <= lo {
			f.fail("randomInt needs min < max")
		}

		n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(hi-lo))
		if err != nil {
			f.fail("random source unavailable")
		}

		return vm.ToValue(lo + n.Int64())
	})

	bindJWT(vm, c, f)

	_ = tapaObj.Set("crypto", c)
}

var jwtAlgorithms = map[string]string{"HS256": "sha256", "HS384": "sha384", "HS512": "sha512"}

// bindJWT adds Tapa.crypto.jwt.{sign,verify,decode} for HMAC-signed tokens.
func bindJWT(vm *goja.Runtime, c *goja.Object, f scriptFuncs) {
	jwtObj := vm.NewObject()

	segment := func(v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			f.fail("token part is not JSON-serialisable")
		}

		return base64.RawURLEncoding.EncodeToString(raw)
	}

	sign := func(alg, signingInput, secret string) string {
		newHash, _ := hashFactory(jwtAlgorithms[alg])
		mac := hmac.New(newHash, []byte(secret))
		mac.Write([]byte(signingInput))

		return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	}

	// sign(payload, secret, {alg?, header?, expiresInSec?, issuedAt?})
	_ = jwtObj.Set("sign", func(call goja.FunctionCall) goja.Value {
		payload, ok := call.Argument(0).Export().(map[string]any)
		if !ok {
			f.fail("payload must be an object")
		}

		secret := f.str(call, 1, "secret")
		alg, header := "HS256", map[string]any{"typ": "JWT"}

		if opts, isObj := call.Argument(2).Export().(map[string]any); isObj {
			if a, has := opts["alg"].(string); has {
				alg = strings.ToUpper(a)
			}

			if h, has := opts["header"].(map[string]any); has {
				for k, v := range h {
					header[k] = v
				}
			}

			now := time.Now().Unix()
			if iat, has := opts["issuedAt"].(bool); has && iat {
				payload["iat"] = now
			}

			if ttl, has := toInt64(opts["expiresInSec"]); has && ttl > 0 {
				payload["exp"] = now + ttl
			}
		}

		if _, known := jwtAlgorithms[alg]; !known {
			f.fail("unsupported JWT algorithm %q (use HS256, HS384 or HS512)", alg)
		}

		header["alg"] = alg
		input := segment(header) + "." + segment(payload)

		return vm.ToValue(input + "." + sign(alg, input, secret))
	})

	// verify(token, secret) -> boolean (signature and, when present, exp)
	_ = jwtObj.Set("verify", func(call goja.FunctionCall) goja.Value {
		parts := strings.Split(f.str(call, 0, "token"), ".")
		if len(parts) != 3 {
			return vm.ToValue(false)
		}

		var header map[string]any
		if !decodeSegment(parts[0], &header) {
			return vm.ToValue(false)
		}

		alg, _ := header["alg"].(string)
		if _, known := jwtAlgorithms[alg]; !known {
			return vm.ToValue(false)
		}

		want := sign(alg, parts[0]+"."+parts[1], f.str(call, 1, "secret"))
		if !hmac.Equal([]byte(want), []byte(parts[2])) {
			return vm.ToValue(false)
		}

		var payload map[string]any
		if decodeSegment(parts[1], &payload) {
			if exp, has := toInt64(payload["exp"]); has && exp < time.Now().Unix() {
				return vm.ToValue(false)
			}
		}

		return vm.ToValue(true)
	})

	// decode(token) -> {header, payload} without verifying the signature
	_ = jwtObj.Set("decode", func(call goja.FunctionCall) goja.Value {
		parts := strings.Split(f.str(call, 0, "token"), ".")
		if len(parts) != 3 {
			f.fail("not a JWT: expected three dot-separated parts")
		}

		var header, payload map[string]any
		if !decodeSegment(parts[0], &header) || !decodeSegment(parts[1], &payload) {
			f.fail("not a JWT: header or payload is not base64url JSON")
		}

		return vm.ToValue(map[string]any{"header": header, "payload": payload})
	})

	_ = c.Set("jwt", jwtObj)
}

func decodeSegment(seg string, into any) bool {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(seg, "="))
	if err != nil {
		return false
	}

	return json.Unmarshal(raw, into) == nil
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), true
	}

	return 0, false
}

// bindEncodingAPI adds Tapa.encoding (and the browser-style btoa/atob globals).
func bindEncodingAPI(vm *goja.Runtime, tapaObj *goja.Object) {
	f := scriptFuncs{vm: vm}
	e := vm.NewObject()

	text := func(fn func(string) (string, error)) func(goja.FunctionCall) goja.Value {
		return func(call goja.FunctionCall) goja.Value {
			out, err := fn(f.str(call, 0, "input"))
			if err != nil {
				f.fail("%s", err.Error())
			}

			return vm.ToValue(out)
		}
	}

	utf8Result := func(b []byte, err error) (string, error) {
		if err != nil {
			return "", err
		}

		if !utf8.Valid(b) {
			return "", fmt.Errorf("decoded bytes are not valid UTF-8 text; use a hex encoding to inspect them")
		}

		return string(b), nil
	}

	_ = e.Set("base64Encode", text(func(s string) (string, error) { return base64.StdEncoding.EncodeToString([]byte(s)), nil }))
	_ = e.Set("base64UrlEncode", text(func(s string) (string, error) { return base64.RawURLEncoding.EncodeToString([]byte(s)), nil }))
	_ = e.Set("hexEncode", text(func(s string) (string, error) { return hex.EncodeToString([]byte(s)), nil }))
	_ = e.Set("urlEncode", text(func(s string) (string, error) { return url.QueryEscape(s), nil }))
	_ = e.Set("urlDecode", text(url.QueryUnescape))

	_ = e.Set("base64Decode", text(func(s string) (string, error) {
		b, err := base64.StdEncoding.DecodeString(padBase64(s))
		return utf8Result(b, err)
	}))
	_ = e.Set("base64UrlDecode", text(func(s string) (string, error) {
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
		return utf8Result(b, err)
	}))
	_ = e.Set("hexDecode", text(func(s string) (string, error) {
		b, err := hex.DecodeString(s)
		return utf8Result(b, err)
	}))

	_ = tapaObj.Set("encoding", e)

	// Browser-compatible globals; only define them when the engine did not.
	if goja.IsUndefined(vm.Get("btoa")) || vm.Get("btoa") == nil {
		_ = vm.Set("btoa", text(func(s string) (string, error) { return base64.StdEncoding.EncodeToString([]byte(s)), nil }))
		_ = vm.Set("atob", text(func(s string) (string, error) {
			b, err := base64.StdEncoding.DecodeString(padBase64(s))
			return utf8Result(b, err)
		}))
	}
}

func padBase64(s string) string {
	s = strings.TrimSpace(s)
	if r := len(s) % 4; r != 0 {
		s += strings.Repeat("=", 4-r)
	}

	return s
}
