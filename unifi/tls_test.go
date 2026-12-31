package unifi

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func tlsController(t *testing.T) (*httptest.Server, []byte) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == loginPathNew {
			w.Header().Set("X-Csrf-Token", "token")
			return
		}
		handleNewStyleSetup(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, certPEM(srv.Certificate().Raw)
}

func certPEM(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

// unrelatedCA is a root that signed nothing the test server presents.
func unrelatedCA(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return certPEM(der)
}

func TestCABundleVerifiesController(t *testing.T) {
	srv, ca := tlsController(t)
	// Username and password, so the probe and the login are verified too.
	c, err := New(context.Background(), &Config{BaseURL: srv.URL, Username: "u", Password: "p", CABundle: ca})
	if err != nil {
		t.Fatal(err)
	}
	if c.Version() != "8.0.0" {
		t.Errorf("version = %q, %v", c.Version(), c.VersionErr())
	}
}

func TestCABundleWrongCAFailsWithoutRetry(t *testing.T) {
	srv, _ := tlsController(t)
	c := apiKeyClient(t, Config{BaseURL: srv.URL, CABundle: unrelatedCA(t)})
	waits := recordWaits(c)

	err := c.Do(context.Background(), http.MethodGet, "status", nil, nil)
	var certErr *tls.CertificateVerificationError
	if !errors.As(err, &certErr) {
		t.Fatalf("err = %v", err)
	}
	if len(*waits) != 0 {
		t.Errorf("retried: %v", *waits)
	}
}

func TestCABundleRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		cfg  Config
		want string
	}{
		"garbage":  {Config{CABundle: []byte("not PEM")}, "no certificate"},
		"insecure": {Config{CABundle: unrelatedCA(t), AllowInsecure: true}, "mutually exclusive"},
	} {
		t.Run(name, func(t *testing.T) {
			tc.cfg.BaseURL, tc.cfg.APIKey = "https://controller.invalid", "k"
			_, err := New(context.Background(), &tc.cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestTLSOptionsKeepTransportSettings(t *testing.T) {
	srv, ca := tlsController(t)
	for name, cfg := range map[string]Config{
		"insecure": {AllowInsecure: true},
		"bundle":   {CABundle: ca},
	} {
		t.Run(name, func(t *testing.T) {
			cfg.BaseURL = srv.URL
			c := apiKeyClient(t, cfg)
			tr := c.c.http.Transport.(*http.Transport)
			if tr.Proxy == nil || !tr.ForceAttemptHTTP2 || tr.MaxIdleConns != 100 ||
				tr.TLSHandshakeTimeout != 10*time.Second {
				t.Errorf("transport settings lost: %+v", tr)
			}
			if c.VersionErr() != nil {
				t.Error(c.VersionErr())
			}
		})
	}
}

func TestCABundleRefusesATransportThatIgnoresIt(t *testing.T) {
	dial := func(network, addr string) (net.Conn, error) {
		return tls.Dial(network, addr, &tls.Config{InsecureSkipVerify: true}) //nolint:gosec // what the bundle would hide
	}
	srv, _ := tlsController(t)
	for setting, transport := range map[string]*http.Transport{
		"InsecureSkipVerify": {TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, //nolint:gosec // the setting under test
		"DialTLSContext":     {DialTLSContext: func(_ context.Context, network, addr string) (net.Conn, error) { return dial(network, addr) }},
		"DialTLS":            {DialTLS: dial}, //nolint:staticcheck // still honored by net/http
	} {
		own := &http.Client{Transport: transport}
		_, err := New(context.Background(), &Config{BaseURL: srv.URL, APIKey: "k", HTTPClient: own, CABundle: unrelatedCA(t)})
		if err == nil || !strings.Contains(err.Error(), setting) {
			t.Errorf("%s: err = %v", setting, err)
		}
	}
}
