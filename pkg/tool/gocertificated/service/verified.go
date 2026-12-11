package service

import (
	"crypto/x509"
	"time"
)

func verified(
	chain []*x509.Certificate,
	roots *x509.CertPool,
	held []*x509.Certificate,
	serverName string,
	now time.Time,
) (bool, string) {
	intermediates := x509.NewCertPool()

	for _, c := range chain[1:] {
		intermediates.AddCert(c)
	}

	for _, c := range held {
		intermediates.AddCert(c)
	}

	_, e := chain[0].Verify(
		x509.VerifyOptions{
			Roots:         roots,
			Intermediates: intermediates,
			DNSName:       serverName,
			CurrentTime:   now,
		},
	)

	if e != nil {
		return false, e.Error()
	}

	return true, ""
}
