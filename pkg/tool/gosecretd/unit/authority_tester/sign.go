package authority_tester

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/errors"
	"math/big"
	"time"
)

func Sign(request string) string {
	block, _ := pem.Decode([]byte(request))
	q, e := x509.ParseCertificateRequest(block.Bytes)
	errors.Panic(e)
	k, f := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	errors.Panic(f)
	now := time.Now()
	t := &x509.Certificate{
		SerialNumber:          big.NewInt(now.UnixNano()),
		Subject:               q.Subject,
		NotBefore:             now,
		NotAfter:              now.AddDate(1, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	b, g := x509.CreateCertificate(rand.Reader, t, t, q.PublicKey, k)
	errors.Panic(g)

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: b}))
}
