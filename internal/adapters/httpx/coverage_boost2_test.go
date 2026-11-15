package httpx

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func writeSelfSignedPEM(t *testing.T) (certPath, keyPath string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "localhost"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	require.NoError(t, err)
	keyDER, err := x509.MarshalECPrivateKey(priv)
	require.NoError(t, err)

	dir := t.TempDir()
	certPath = filepath.Join(dir, "cert.pem")
	keyPath = filepath.Join(dir, "key.pem")
	require.NoError(t, os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600))
	require.NoError(t, os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600))
	return certPath, keyPath
}

func TestCoverageBoost2_CookieJarTLSProxyAndCache(t *testing.T) {
	// Cookie jar: SetCookies, ListCookies, DeleteCookie, Clear, defaultCookiePath.
	jar := NewWorkspaceCookieJar()
	u, err := url.Parse("https://example.com/app/page")
	require.NoError(t, err)
	jar.SetCookies(u, []*http.Cookie{
		{Name: "sid", Value: "123", Path: "/app"},
		{Name: "theme", Value: "dark"},
	})
	cookies := jar.ListCookies()
	assert.Len(t, cookies, 2)
	jar.DeleteCookie("example.com", "/app", "sid")
	assert.Len(t, jar.ListCookies(), 1)
	jar.Clear()
	assert.Empty(t, jar.ListCookies())
	uEmpty, _ := url.Parse("https://example.com")
	uOne, _ := url.Parse("https://example.com/a")
	uTwo, _ := url.Parse("https://example.com/a/b/c")
	assert.Equal(t, "/", defaultCookiePath(uEmpty))
	assert.Equal(t, "/", defaultCookiePath(uOne))
	assert.Equal(t, "/a/b", defaultCookiePath(uTwo))

	// TLS config with CA cert + client cert/key.
	certPath, keyPath := writeSelfSignedPEM(t)
	tlsCfg, err := buildTLSConfig(domain.Request{
		VerifySSL:      true,
		CACertPath:     certPath,
		ClientCertPath: certPath,
		ClientKeyPath:  keyPath,
	})
	require.NoError(t, err)
	assert.NotNil(t, tlsCfg.RootCAs)
	assert.Len(t, tlsCfg.Certificates, 1)

	// fileStamp returns non-empty for real files and "missing" for missing files.
	assert.NotEmpty(t, fileStamp(certPath))
	assert.Equal(t, "missing", fileStamp(filepath.Join(t.TempDir(), "missing.pem")))

	// Body cache put + lookup.
	cache := newBodyCache(4, 1024, 4096)
	cache.put("k1", []byte("hello body"))
	got, ok := cache.get("k1")
	assert.True(t, ok)
	assert.Equal(t, "hello body", string(got))

	// Redirect port helper.
	httpU, _ := url.Parse("http://example.com/x")
	httpsU, _ := url.Parse("https://example.com/x")
	portU, _ := url.Parse("https://example.com:8443/x")
	assert.Equal(t, "80", effectivePort(httpU))
	assert.Equal(t, "443", effectivePort(httpsU))
	assert.Equal(t, "8443", effectivePort(portU))

	// Codegen edge cases.
	assert.Equal(t, "Hello", capitalizeFirst("hello"))
	assert.Equal(t, "Get", capitalizeFirst(""))
	assert.Contains(t, rustString("a\"b\\c\nd"), "\\n")

	// Cover additional body cache and digest helpers.
	cache.put("k2", []byte("second"))
	cache.put("k3", []byte("third"))
	cache.put("k4", []byte("fourth"))
	cache.put("k5", []byte("fifth"))
	assert.NotEmpty(t, randomHex(8))
	assert.True(t, offersQop("auth, auth-int", "auth"))
	assert.False(t, offersQop("auth-int", "auth"))
}
