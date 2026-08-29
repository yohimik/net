//go:build !darwin

// TINYGO: trust roots for the HTTPS client, everywhere but darwin.

package http

import "crypto/tls"

// defaultTLSConfig returns the config the client dials HTTPS with. Off darwin
// crypto/x509 loads the system roots from the well-known certificate files
// itself, so the zero config — which is what a nil *tls.Config means to
// crypto/tls — is already the right one.
func defaultTLSConfig() *tls.Config {
	return nil
}
