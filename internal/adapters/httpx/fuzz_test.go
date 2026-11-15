package httpx

import "testing"

func FuzzFilterAndDigest(f *testing.F) {
	f.Add(`{"a":[1,2,{"b":"c"}]}`, `.a[] | select(type=="number")`, `Digest realm="r", nonce="n", qop="auth,auth-int", algorithm=SHA-256, opaque="o"`)
	f.Add(`[1,2,3]`, `$[0]`, `Digest realm=`)
	f.Add(`{}`, `.. | .a?`, `Basic x, Digest realm="a\"b",nonce=`)

	f.Fuzz(func(_ *testing.T, doc, expr, challenge string) {
		_, _ = FilterJSON(doc, expr)
		_ = parseDigestChallenge(challenge)
		_, _, _ = pickDigestChallenge([]string{challenge})
	})
}
