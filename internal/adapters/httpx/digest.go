package httpx

import (
	"crypto/md5" // #nosec G501 -- required by HTTP Digest (RFC 7616 MD5 algorithm)
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"
)

// digestAlgorithm describes one supported RFC 7616 hash algorithm.
type digestAlgorithm struct {
	name    string // canonical name echoed back in the header
	session bool   // "-sess" variant
	newHash func() hash.Hash
	rank    int // higher is stronger
}

var digestAlgorithms = map[string]digestAlgorithm{
	"":                 {name: "MD5", newHash: md5.New, rank: 1},
	"MD5":              {name: "MD5", newHash: md5.New, rank: 1},
	"MD5-SESS":         {name: "MD5-sess", session: true, newHash: md5.New, rank: 1},
	"SHA-256":          {name: "SHA-256", newHash: sha256.New, rank: 2},
	"SHA-256-SESS":     {name: "SHA-256-sess", session: true, newHash: sha256.New, rank: 2},
	"SHA-512-256":      {name: "SHA-512-256", newHash: sha512.New512_256, rank: 3},
	"SHA-512-256-SESS": {name: "SHA-512-256-sess", session: true, newHash: sha512.New512_256, rank: 3},
}

// parseDigestChallenge extracts key-value pairs from a WWW-Authenticate: Digest header,
// respecting commas inside double-quoted realm or opaque values.
func parseDigestChallenge(header string) map[string]string {
	out := make(map[string]string)

	trimmed := strings.TrimSpace(header)
	if len(trimmed) >= 6 && strings.EqualFold(trimmed[:6], "digest") {
		trimmed = strings.TrimSpace(trimmed[6:])
	}

	for _, part := range splitDigestCommaList(trimmed) {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}

		out[strings.ToLower(strings.TrimSpace(k))] = unquoteDigest(strings.TrimSpace(v))
	}

	return out
}

// unquoteDigest strips surrounding quotes and resolves \" and \\ escapes.
func unquoteDigest(v string) string {
	if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return v
	}

	inner := v[1 : len(v)-1]
	return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(inner)
}

// quoteDigest escapes a value for use inside a quoted-string in the Authorization header.
func quoteDigest(v string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v)
}

func splitDigestCommaList(s string) []string {
	var parts []string
	inQuotes := false
	escaped := false
	start := 0

	for i := 0; i < len(s); i++ {
		c := s[i]

		if escaped {
			escaped = false
			continue
		}

		if c == '\\' && inQuotes {
			escaped = true
			continue
		}

		if c == '"' {
			inQuotes = !inQuotes
			continue
		}

		if c == ',' && !inQuotes {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}

	if start <= len(s) {
		parts = append(parts, s[start:])
	}

	return parts
}

// offersQop reports whether the comma-separated qop list contains token.
func offersQop(qop, token string) bool {
	for _, t := range strings.Split(qop, ",") {
		if strings.EqualFold(strings.TrimSpace(t), token) {
			return true
		}
	}

	return false
}

// pickDigestChallenge chooses the strongest supported Digest challenge among all
// WWW-Authenticate header values (a server may list Basic first, or several Digest variants).
func pickDigestChallenge(values []string) (map[string]string, digestAlgorithm, bool) {
	var (
		best     map[string]string
		bestAlgo digestAlgorithm
	)

	for _, v := range values {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(v)), "digest ") {
			continue
		}

		params := parseDigestChallenge(v)
		algo, ok := digestAlgorithms[strings.ToUpper(params["algorithm"])]
		if !ok || params["realm"] == "" || params["nonce"] == "" {
			continue
		}

		if best == nil || algo.rank > bestAlgo.rank {
			best, bestAlgo = params, algo
		}
	}

	return best, bestAlgo, best != nil
}

// buildDigestFromChallenges answers the strongest supported Digest challenge using RFC 7616:
// MD5, SHA-256 and SHA-512/256 (and their -sess forms), qop=auth and qop=auth-int.
func buildDigestFromChallenges(method, uri, username, password string, body []byte, wwwAuthValues []string) (string, bool) {
	params, algo, ok := pickDigestChallenge(wwwAuthValues)
	if !ok {
		return "", false
	}

	realm, nonce, opaque := params["realm"], params["nonce"], params["opaque"]
	hexHash := func(s string) string {
		h := algo.newHash()
		h.Write([]byte(s))
		return hex.EncodeToString(h.Sum(nil))
	}

	qop := ""
	switch qopOffer := params["qop"]; {
	case offersQop(qopOffer, "auth"):
		qop = "auth"
	case offersQop(qopOffer, "auth-int"):
		qop = "auth-int"
	}

	cnonce := randomHex(8)
	const nc = "00000001"

	ha1 := hexHash(username + ":" + realm + ":" + password)
	if algo.session {
		ha1 = hexHash(ha1 + ":" + nonce + ":" + cnonce)
	}

	ha2Input := method + ":" + uri
	if qop == "auth-int" {
		ha2Input += ":" + hexHash(string(body))
	}

	ha2 := hexHash(ha2Input)

	var response string
	if qop != "" {
		response = hexHash(strings.Join([]string{ha1, nonce, nc, cnonce, qop, ha2}, ":"))
	} else {
		response = hexHash(strings.Join([]string{ha1, nonce, ha2}, ":"))
	}

	var b strings.Builder
	fmt.Fprintf(&b, `Digest username="%s", realm="%s", nonce="%s", uri="%s"`,
		quoteDigest(username), quoteDigest(realm), quoteDigest(nonce), quoteDigest(uri))

	if params["algorithm"] != "" {
		fmt.Fprintf(&b, `, algorithm=%s`, algo.name)
	}

	if qop != "" {
		fmt.Fprintf(&b, `, qop=%s, nc=%s, cnonce="%s"`, qop, nc, cnonce)
	} else if algo.session {
		fmt.Fprintf(&b, `, cnonce="%s"`, cnonce)
	}

	fmt.Fprintf(&b, `, response="%s"`, response)

	if opaque != "" {
		fmt.Fprintf(&b, `, opaque="%s"`, quoteDigest(opaque))
	}

	return b.String(), true
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("httpx: system randomness unavailable: %v", err))
	}

	return hex.EncodeToString(b)
}
