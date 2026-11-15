package httpx

import (
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding/unicode"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	maxInlineBodyBytes = 2 * 1024 * 1024  // inline body cap sent to the WebView
	maxResponseRead    = 50 * 1024 * 1024 // hard cap on decoded bytes read from the network
	maxZstdMemory      = 64 << 20

	// partialBodyHeader is added to the response headers when the body is incomplete, so the UI
	// can tell a cut-off stream or oversized download from a complete response.
	partialBodyHeader = "X-Tapa-Partial-Body"
)

// bodyRead is the decoded response payload plus the reason it may be incomplete.
type bodyRead struct {
	data    []byte
	partial string // empty when the body is complete
}

// readResponseBody reads and decodes the response body (stacked Content-Encoding values are
// undone in reverse order). It keeps what it has read when the request deadline fires mid-stream
// (SSE, long polling) or the connection drops, and reports that in bodyRead.partial. Reads stop
// at maxResponseRead decoded bytes.
func readResponseBody(resp *http.Response) (bodyRead, error) {
	reader, closeDecoders, err := decodeStack(resp.Body, contentEncodings(resp.Header))
	if err != nil {
		if errors.Is(err, io.EOF) {
			return bodyRead{data: []byte{}}, nil
		}

		return bodyRead{}, err
	}

	defer closeDecoders()

	var buf bytes.Buffer
	_, copyErr := io.Copy(&buf, io.LimitReader(reader, maxResponseRead+1))

	out := bodyRead{data: buf.Bytes()}
	if len(out.data) > maxResponseRead {
		out.data = out.data[:maxResponseRead]
		out.partial = fmt.Sprintf("body exceeded the %d MB read limit and was cut", maxResponseRead>>20)
		return out, nil
	}

	if copyErr != nil {
		if len(out.data) > 0 && isStreamCut(copyErr) {
			out.partial = "response was still streaming when the connection closed or the timeout fired"
			return out, nil
		}

		return bodyRead{}, copyErr
	}

	return out, nil
}

// isStreamCut reports errors that mean "the stream ended early" rather than "the request failed".
func isStreamCut(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		os.IsTimeout(err)
}

// contentEncodings lists the codecs in header order, without identity entries.
func contentEncodings(h http.Header) []string {
	var out []string
	for _, v := range h.Values("Content-Encoding") {
		for _, enc := range strings.Split(v, ",") {
			enc = strings.ToLower(strings.TrimSpace(enc))
			if enc != "" && enc != "identity" {
				out = append(out, enc)
			}
		}
	}

	return out
}

// decodeStack wraps body with a decoder per encoding, last-applied first, and returns a func
// that releases decoder resources.
func decodeStack(body io.Reader, encodings []string) (io.Reader, func(), error) {
	var closers []func()
	closeAll := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
	}

	reader := body
	for i := len(encodings) - 1; i >= 0; i-- {
		next, closer, err := newDecoder(reader, encodings[i])
		if err != nil {
			closeAll()
			return nil, nil, err
		}

		reader = next
		if closer != nil {
			closers = append(closers, closer)
		}
	}

	return reader, closeAll, nil
}

func newDecoder(r io.Reader, encoding string) (io.Reader, func(), error) {
	switch encoding {
	case "gzip", "x-gzip":
		gz, err := gzip.NewReader(r)
		if err != nil {
			return nil, nil, err
		}

		return gz, func() { _ = gz.Close() }, nil

	case "deflate":
		return newDeflateReader(r)

	case "br":
		return brotli.NewReader(r), nil, nil

	case "zstd":
		dec, err := zstd.NewReader(r, zstd.WithDecoderMaxMemory(maxZstdMemory), zstd.WithDecoderConcurrency(1))
		if err != nil {
			return nil, nil, err
		}

		return dec, dec.Close, nil

	default:
		// Unknown codec: pass the bytes through untouched.
		return r, nil, nil
	}
}

// newDeflateReader handles both zlib-wrapped DEFLATE (RFC 9110) and the raw streams some servers send.
func newDeflateReader(r io.Reader) (io.Reader, func(), error) {
	br := bufio.NewReader(r)

	head, err := br.Peek(2)
	if err != nil {
		if len(head) == 0 {
			return nil, nil, io.EOF
		}

		return br, nil, nil
	}

	isZlib := head[0]&0x0f == 8 && (int(head[0])<<8|int(head[1]))%31 == 0
	if isZlib {
		zr, zErr := zlib.NewReader(br)
		if zErr != nil {
			return nil, nil, zErr
		}

		return zr, func() { _ = zr.Close() }, nil
	}

	fl := flate.NewReader(br)
	return fl, func() { _ = fl.Close() }, nil
}

// decodeCharset converts a body declared as a non-UTF-8 charset (Content-Type parameter or BOM)
// to UTF-8. Bodies without a declaration are returned untouched.
func decodeCharset(contentType string, raw []byte) []byte {
	switch {
	case bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}):
		return raw[3:]

	case bytes.HasPrefix(raw, []byte{0xFF, 0xFE}), bytes.HasPrefix(raw, []byte{0xFE, 0xFF}):
		decoded, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder().Bytes(raw)
		if err == nil {
			return decoded
		}

		return raw
	}

	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return raw
	}

	label := strings.TrimSpace(params["charset"])
	if label == "" {
		return raw
	}

	enc, name := charset.Lookup(label)
	if enc == nil || name == "utf-8" {
		return raw
	}

	decoded, err := enc.NewDecoder().Bytes(raw)
	if err != nil {
		return raw
	}

	return decoded
}

// cutAtRuneBoundary returns the longest prefix of b that is at most max bytes and does not end
// inside a multi-byte UTF-8 sequence.
func cutAtRuneBoundary(b []byte, max int) []byte {
	if len(b) <= max {
		return b
	}

	cut := max
	for cut > 0 && !utf8.RuneStart(b[cut]) {
		cut--
	}

	return b[:cut]
}

func isBinaryContent(contentType string, body []byte) bool {
	ct := strings.ToLower(contentType)
	if strings.HasPrefix(ct, "image/") ||
		strings.HasPrefix(ct, "audio/") ||
		strings.HasPrefix(ct, "video/") ||
		strings.Contains(ct, "octet-stream") ||
		strings.Contains(ct, "pdf") ||
		strings.Contains(ct, "zip") {
		return true
	}

	sampleLen := min(len(body), 512)
	for _, b := range body[:sampleLen] {
		if b == 0 {
			return true
		}
	}

	return false
}

// shapedBody is the response payload as presented to the UI.
type shapedBody struct {
	text      string
	hex       string
	isBinary  bool
	truncated bool
	full      []byte // full text body when it exceeded the inline cap, for the full-body cache
}

// shapeBody applies charset decoding, binary detection and the inline cap.
func shapeBody(contentType string, read bodyRead) shapedBody {
	text := decodeCharset(contentType, read.data)

	if isBinaryContent(contentType, text) {
		previewLen := min(len(read.data), 2048)

		return shapedBody{
			text:      fmt.Sprintf("[Binary payload: %d bytes, %s]", len(read.data), contentType),
			hex:       hex.Dump(read.data[:previewLen]),
			isBinary:  true,
			truncated: read.partial != "",
		}
	}

	if len(text) > maxInlineBodyBytes {
		return shapedBody{
			text:      string(cutAtRuneBoundary(text, maxInlineBodyBytes)),
			truncated: true,
			full:      text,
		}
	}

	return shapedBody{text: string(text), truncated: read.partial != ""}
}

func responseCookies(resp *http.Response) []domain.KeyValue {
	cookies := resp.Cookies()
	out := make([]domain.KeyValue, 0, len(cookies))

	for i, c := range cookies {
		out = append(out, domain.KeyValue{
			ID:      fmt.Sprintf("rc-%d", i),
			Key:     c.Name,
			Value:   c.Value,
			Enabled: true,
		})
	}

	return out
}

func flattenHeaders(h http.Header) []domain.KeyValue {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	out := make([]domain.KeyValue, 0, len(h))
	idx := 0

	for _, k := range keys {
		for _, v := range h[k] {
			out = append(out, domain.KeyValue{
				ID:      fmt.Sprintf("hdr-%d", idx),
				Key:     k,
				Value:   v,
				Enabled: true,
			})
			idx++
		}
	}

	return out
}
