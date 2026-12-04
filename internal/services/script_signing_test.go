package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// TestPreRequestScriptCanSignARequestEndToEnd is the signed-API workflow: a pre-request script
// computes an HMAC over timestamp+body using an environment secret and adds it as a header; the
// server verifies it. It also proves the script's variables reach the sent request.
func TestPreRequestScriptCanSignARequestEndToEnd(t *testing.T) {
	const secret = "shhh-its-a-secret"

	var gotSig, gotTS, gotBody, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody, gotSig, gotTS, gotAuth = string(b), r.Header.Get("X-Signature"), r.Header.Get("X-Timestamp"), r.Header.Get("Authorization")
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), testAdapters())

	_, err = svc.SaveEnvironment(ctx, domain.Environment{ID: "env1", Name: "E", Variables: []domain.KeyValue{
		{ID: "v1", Key: "apiSecret", Value: secret, IsSecret: true, Enabled: true},
	}})
	require.NoError(t, err)

	req := domain.Request{
		ID: "r1", CollectionID: "col-starter", Name: "signed", Method: domain.MethodPOST, URL: srv.URL + "/orders",
		BodyFormat: domain.BodyJSON, Body: `{"amount":42}`, VerifySSL: true, TimeoutMs: 5000, AutoEncodeURL: true,
		Headers: []domain.KeyValue{{ID: "h1", Key: "X-Signature", Value: "{{signature}}", Enabled: true}},
		PreRequestScript: `
		  var ts = '1700000000';
		  Tapa.env.set('signature', Tapa.crypto.hmac('sha256', Tapa.env.get('apiSecret'), ts + '.' + Tapa.request.body));
		  Tapa.request.setHeader('X-Timestamp', ts);
		  Tapa.request.setHeader('Authorization', 'Bearer ' + Tapa.crypto.jwt.sign({sub: 'svc'}, Tapa.env.get('apiSecret')));
		`,
	}
	saved, err := svc.SaveRequest(ctx, req)
	require.NoError(t, err)

	res, err := svc.ExecuteRequest(ctx, saved, "env1", "exec-1")
	require.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("1700000000." + `{"amount":42}`))
	want := hex.EncodeToString(mac.Sum(nil))

	assert.Equal(t, `{"amount":42}`, gotBody)
	assert.Equal(t, "1700000000", gotTS)
	assert.Equal(t, want, gotSig, "the server can verify the signature the script computed")
	assert.Contains(t, gotAuth, "Bearer eyJ", "a JWT built in the script reached the wire")

	assert.NotContains(t, res.WireAudit.URL, secret)
	assert.Equal(t, want, res.ScriptOutput.EnvUpdates["signature"], "variables the script set are reported to the UI")
}
