package importers

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mattn/go-shellwords"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// curlShortValueFlags take an argument; any characters after one in a bundle are that argument.
const curlShortValueFlags = "XHduFAebxmowT"

// curlSkippedValueFlags consume one argument that TAPA has no equivalent for.
var curlSkippedValueFlags = map[string]bool{
	"-F": true, "--form": true, "--form-string": true,
	"--cacert": true, "--cert": true, "--key": true, "--max-redirs": true, "--resolve": true,
	"-T": true, "--upload-file": true, "-x": true, "--proxy": true,
	"--connect-timeout": true, "-m": true, "--max-time": true, "--retry": true,
	"-o": true, "--output": true, "-w": true, "--write-out": true,
}

// ParseCURL converts a cURL command string into a populated domain.Request. It mirrors curl's own
// defaults: redirects are followed only with -L, and -d without a Content-Type is form-encoded.
func ParseCURL(cmd string) (domain.Request, error) {
	cleaned := strings.ReplaceAll(cmd, "\\\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\\\n", " ")
	cleaned = expandANSIQuotes(cleaned)

	args, err := shellwords.Parse(strings.TrimSpace(cleaned))
	if err != nil {
		return domain.Request{}, fmt.Errorf("parse cURL shellwords: %w", err)
	}

	if len(args) == 0 {
		return domain.Request{}, fmt.Errorf("empty cURL command")
	}

	req := domain.Request{
		ID:            domain.NewID("req-"),
		Method:        domain.MethodGET,
		BodyFormat:    domain.BodyNone,
		TimeoutMs:     30000,
		MaxRedirects:  10,
		VerifySSL:     true,
		AutoEncodeURL: true,
		UpdatedAt:     time.Now().UTC(),
	}

	args = expandBundledShortFlags(args)

	state := curlParseState{req: &req, args: args}
	for state.i = 0; state.i < len(state.args); state.i++ {
		if state.i == 0 && strings.EqualFold(state.args[state.i], "curl") {
			continue
		}
		state.applyArg(state.args[state.i])
	}

	if req.URL == "" {
		return req, fmt.Errorf("no URL found in cURL command")
	}

	req.Name = string(req.Method) + " " + req.URL

	if state.hasData {
		applyCURLBody(&req)
	}

	return req, nil
}

type curlParseState struct {
	req            *domain.Request
	args           []string
	i              int
	methodExplicit bool
	hasData        bool
}

func (s *curlParseState) next() (string, bool) {
	if s.i+1 >= len(s.args) {
		return "", false
	}
	s.i++

	return s.args[s.i], true
}

func (s *curlParseState) addHeader(key, value string) {
	s.req.Headers = append(s.req.Headers, domain.KeyValue{
		ID:      domain.NewID("hd-"),
		Key:     strings.TrimSpace(key),
		Value:   strings.TrimSpace(value),
		Enabled: true,
	})
}

func (s *curlParseState) appendData(chunk string) {
	// curl joins repeated data options with "&".
	if s.hasData {
		s.req.Body += "&"
	}
	s.req.Body += chunk
	s.hasData = true
	if !s.methodExplicit {
		s.req.Method = domain.MethodPOST
	}
}

func (s *curlParseState) applyArg(arg string) {
	switch arg {
	case "-I", "--head":
		s.req.Method = domain.MethodHEAD
		s.methodExplicit = true
	case "-k", "--insecure":
		s.req.VerifySSL = false
	case "-L", "--location":
		s.req.FollowRedirects = true
	default:
		if s.applyValueFlag(arg) {
			return
		}
		if curlSkippedValueFlags[arg] {
			s.next()
			return
		}
		if !strings.HasPrefix(arg, "-") && s.req.URL == "" {
			s.req.URL = arg
		}
	}
}

func (s *curlParseState) applyValueFlag(arg string) bool {
	if s.applyHeaderFlag(arg) || s.applyDataFlag(arg) {
		return true
	}

	switch arg {
	case "-X", "--request":
		if v, ok := s.next(); ok {
			s.req.Method = domain.HTTPMethod(strings.ToUpper(v))
			s.methodExplicit = true
		}
		return true
	case "--url":
		if v, ok := s.next(); ok {
			s.req.URL = v
		}
		return true
	case "-u", "--user":
		if v, ok := s.next(); ok {
			user, pass, _ := strings.Cut(v, ":")
			s.req.Auth = domain.AuthConfig{Type: domain.AuthBasic, BasicUsername: user, BasicPassword: pass}
		}
		return true
	default:
		return false
	}
}

func (s *curlParseState) applyHeaderFlag(arg string) bool {
	switch arg {
	case "-H", "--header":
		if v, ok := s.next(); ok {
			if k, val, found := strings.Cut(v, ":"); found {
				s.addHeader(k, val)
			}
		}
		return true
	case "-A", "--user-agent":
		if v, ok := s.next(); ok {
			s.addHeader("User-Agent", v)
		}
		return true
	case "-e", "--referer":
		if v, ok := s.next(); ok {
			s.addHeader("Referer", v)
		}
		return true
	case "-b", "--cookie":
		if v, ok := s.next(); ok {
			s.addHeader("Cookie", v)
		}
		return true
	default:
		return false
	}
}

func (s *curlParseState) applyDataFlag(arg string) bool {
	switch arg {
	case "-d", "--data", "--data-raw", "--data-binary", "--data-ascii":
		if v, ok := s.next(); ok {
			s.appendData(v)
		}
		return true
	case "--data-urlencode":
		if v, ok := s.next(); ok {
			s.appendData(encodeDataURLEncode(v))
		}
		return true
	case "--json":
		if v, ok := s.next(); ok {
			s.appendData(v)
			s.addHeader("Content-Type", "application/json")
			s.addHeader("Accept", "application/json")
		}
		return true
	default:
		return false
	}
}

// applyCURLBody picks the body format and adds curl's default form Content-Type when none was given.
func applyCURLBody(req *domain.Request) {
	trimmed := strings.TrimSpace(req.Body)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		req.BodyFormat = domain.BodyJSON
		return
	}

	req.BodyFormat = domain.BodyRaw

	for _, h := range req.Headers {
		if strings.EqualFold(h.Key, "content-type") {
			return
		}
	}

	req.Headers = append(req.Headers, domain.KeyValue{
		ID:      domain.NewID("hd-"),
		Key:     "Content-Type",
		Value:   "application/x-www-form-urlencoded",
		Enabled: true,
	})
}

// encodeDataURLEncode implements curl's --data-urlencode forms "name=content" and "content".
func encodeDataURLEncode(v string) string {
	if name, content, ok := strings.Cut(v, "="); ok {
		if name == "" {
			return url.QueryEscape(content)
		}

		return name + "=" + url.QueryEscape(content)
	}

	return url.QueryEscape(v)
}

// expandBundledShortFlags splits bundles like -sSL, -kX POST and -XPOST into separate arguments.
func expandBundledShortFlags(args []string) []string {
	out := make([]string, 0, len(args))

	for _, a := range args {
		if len(a) < 3 || a[0] != '-' || a[1] == '-' {
			out = append(out, a)
			continue
		}

		letters := a[1:]
		if !allLetters(letters) && !strings.ContainsRune(curlShortValueFlags, rune(letters[0])) {
			out = append(out, a)
			continue
		}

		for i := 0; i < len(letters); i++ {
			ch := letters[i]
			out = append(out, "-"+string(ch))

			if strings.IndexByte(curlShortValueFlags, ch) >= 0 {
				if i+1 < len(letters) {
					out = append(out, letters[i+1:])
				}

				break
			}
		}
	}

	return out
}

func allLetters(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}

	return true
}

// expandANSIQuotes rewrites bash $'...' strings (what browsers emit for bodies containing newlines)
// into plain single-quoted strings, decoding the C-style escapes, so the POSIX tokenizer can read them.
func expandANSIQuotes(s string) string {
	var out strings.Builder

	inSingle, inDouble := false, false

	for i := 0; i < len(s); i++ {
		c := s[i]

		switch {
		case inSingle:
			out.WriteByte(c)
			if c == '\'' {
				inSingle = false
			}

		case inDouble:
			out.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				out.WriteByte(s[i])
			} else if c == '"' {
				inDouble = false
			}

		case c == '$' && i+1 < len(s) && s[i+1] == '\'':
			decoded, consumed := decodeANSIString(s[i+2:])
			out.WriteString("'" + strings.ReplaceAll(decoded, "'", `'\''`) + "'")
			i += consumed

		case c == '\'':
			inSingle = true
			out.WriteByte(c)

		case c == '"':
			inDouble = true
			out.WriteByte(c)

		default:
			out.WriteByte(c)
		}
	}

	return out.String()
}

// decodeANSIString decodes the body of a $'...' string up to its closing quote and returns the text
// plus the number of input bytes consumed, including the closing quote.
func decodeANSIString(s string) (string, int) {
	var out strings.Builder

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' {
			return out.String(), i + 2
		}

		if c != '\\' || i+1 >= len(s) {
			out.WriteByte(c)
			continue
		}

		i++
		switch e := s[i]; e {
		case 'n':
			out.WriteByte('\n')
		case 't':
			out.WriteByte('\t')
		case 'r':
			out.WriteByte('\r')
		case 'a':
			out.WriteByte(7)
		case 'b':
			out.WriteByte(8)
		case 'f':
			out.WriteByte(12)
		case 'v':
			out.WriteByte(11)
		case 'e', 'E':
			out.WriteByte(27)
		case 'x':
			if v, n := parseHex(s[i+1:], 2); n > 0 {
				out.WriteByte(byte(v))
				i += n
			}
		case 'u', 'U':
			width := 4
			if e == 'U' {
				width = 8
			}

			if v, n := parseHex(s[i+1:], width); n > 0 && utf8.ValidRune(rune(v)) {
				out.WriteRune(rune(v))
				i += n
			}
		default:
			// \\ \' \" \? and unknown escapes keep the escaped character.
			out.WriteByte(e)
		}
	}

	return out.String(), len(s) + 1
}

func parseHex(s string, maxDigits int) (int64, int) {
	n := 0
	for n < len(s) && n < maxDigits && isHexDigit(s[n]) {
		n++
	}

	if n == 0 {
		return 0, 0
	}

	v, _ := strconv.ParseInt(s[:n], 16, 64)

	return v, n
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}
