package certificate_tester

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"math/big"
	"net"
	"testing"
	"time"
)

func New(t *testing.T) *Certificate {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	assert.FatalOnError(t, e)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: constant.Localhost},
		DNSNames:     []string{constant.Localhost},
		IPAddresses: []net.IP{
			net.IPv4(127, 0, 0, 1),
			net.IPv6loopback,
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	b, f := x509.CreateCertificate(
		rand.Reader,
		template,
		template,
		&key.PublicKey,
		key,
	)
	assert.FatalOnError(t, f)
	parsed, g := x509.ParseCertificate(b)
	assert.FatalOnError(t, g)
	roots := x509.NewCertPool()
	roots.AddCert(parsed)

	return &Certificate{
		pair:  tls.Certificate{Certificate: [][]byte{b}, PrivateKey: key},
		roots: roots,
		t:     t,
	}
}
