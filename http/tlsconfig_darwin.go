//go:build darwin

// TINYGO: darwin trust roots for the HTTPS client.

package http

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"sync"
)

// certFileEnv is the environment variable crypto/x509 itself honours on unix
// for an alternative root bundle; honouring it here keeps the two consistent.
const certFileEnv = "SSL_CERT_FILE"

// darwinCertFile is the PEM bundle macOS ships. crypto/x509 does not read it on
// darwin — it defers to the system verifier — so the client has to.
const darwinCertFile = "/etc/ssl/cert.pem"

var darwinRoots struct {
	once sync.Once
	pool *x509.CertPool
}

// defaultTLSConfig returns the config the client dials HTTPS with.
//
// On darwin, crypto/x509 verifies certificates through the platform verifier
// rather than through a root pool, and TinyGo's crypto/x509/internal/macos is a
// stub, so a nil RootCAs makes every verification fail. Handing the config a
// non-nil pool sends x509 down its pure-Go chain-building path instead, which
// works. The roots come from $SSL_CERT_FILE if set, otherwise from the bundle
// macOS ships at /etc/ssl/cert.pem.
//
// If neither file can be read the config is returned without RootCAs, so the
// failure surfaces as an ordinary verification error naming the certificate
// rather than as a silently skipped check.
func defaultTLSConfig() *tls.Config {
	darwinRoots.once.Do(loadDarwinRoots)
	if darwinRoots.pool == nil {
		return nil
	}
	return &tls.Config{RootCAs: darwinRoots.pool}
}

func loadDarwinRoots() {
	path := os.Getenv(certFileEnv)
	if path == "" {
		path = darwinCertFile
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		return
	}
	pool := x509.NewCertPool()
	if pool.AppendCertsFromPEM(pem) {
		darwinRoots.pool = pool
	}
}
