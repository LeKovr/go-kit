package httpserver

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWithTLSConfig(t *testing.T) {
	fixture := httptest.NewTLSServer(nil)
	defer fixture.Close()
	serverCert := fixture.TLS.Certificates[0]

	// Trust a self-signed client certificate for this test.
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, public, private)
	if err != nil {
		t.Fatal(err)
	}
	clientLeaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	clientCAs := x509.NewCertPool()
	clientCAs.AddCert(clientLeaf)

	for _, tc := range []struct {
		name    string
		files   TLSConfig
		getCert func(*tls.ClientHelloInfo) (*tls.Certificate, error)
	}{
		{name: "callback", getCert: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return &serverCert, nil }},
		{name: "files", files: writeTestCertFiles(t, serverCert)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Leave spare capacity to catch net/http appending to the caller's ALPN slice.
			protos := []string{"http/1.1", "original"}
			tlsCfg := &tls.Config{
				NextProtos:     protos[:1],
				GetCertificate: tc.getCert,
				ClientAuth:     tls.RequireAndVerifyClientCert,
				ClientCAs:      clientCAs,
			}
			cfg := Config{TLS: tc.files}
			ln := newTestListener(t)
			srv := New(cfg).WithTLSConfig(tlsCfg).WithListener(ln)
			tlsCfg.ClientAuth = tls.NoClientCert // The service took its copy in WithTLSConfig.
			srv.ServeMux().HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
			startHTTPService(t, srv)

			url := "https://" + ln.Addr().String()
			client := fixture.Client()
			client.Timeout = 5 * time.Second
			if resp, err := client.Get(url); err == nil {
				resp.Body.Close()
				t.Fatal("request without client certificate succeeded")
			}
			tr := client.Transport.(*http.Transport).Clone()
			tr.TLSClientConfig.Certificates = []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: private}}
			defer tr.CloseIdleConnections()
			client = &http.Client{Transport: tr, Timeout: client.Timeout}
			resp, err := client.Get(url)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if len(tlsCfg.NextProtos) != 1 || protos[1] != "original" {
				t.Fatalf("caller ALPN protocols changed: %q, backing slice %q", tlsCfg.NextProtos, protos)
			}
			if resp.StatusCode != http.StatusNoContent {
				t.Fatalf("status = %d", resp.StatusCode)
			}
		})
	}
}

func TestWithNilTLSConfigUsesFiles(t *testing.T) {
	fixture := httptest.NewTLSServer(nil)
	defer fixture.Close()
	files := writeTestCertFiles(t, fixture.TLS.Certificates[0])
	ln := newTestListener(t)
	srv := New(Config{TLS: files}).WithListener(ln).WithTLSConfig(nil)
	startHTTPService(t, srv)
	client := fixture.Client()
	client.Timeout = 5 * time.Second
	resp, err := client.Get("https://" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func writeTestCertFiles(t *testing.T, pair tls.Certificate) TLSConfig {
	t.Helper()
	key, err := x509.MarshalPKCS8PrivateKey(pair.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files := TLSConfig{CertFile: filepath.Join(dir, "server.crt"), KeyFile: filepath.Join(dir, "server.key")}
	if err := os.WriteFile(files.CertFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(files.KeyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), 0600); err != nil {
		t.Fatal(err)
	}
	return files
}

func startHTTPService(t *testing.T, srv *Service) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
}
