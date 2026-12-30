package certificate_authority

import (
	"bytes"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
	"time"
)

func ImportRoot(
	c *x509.Certificate,
	now time.Time,
) (*Authority, error) {
	if !c.IsCA || c.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, validation.New(constant.RootNotAuthority)
	}

	if !bytes.Equal(c.RawSubject, c.RawIssuer) {
		return nil, validation.New(constant.RootIssuedElsewhere)
	}

	if e := c.CheckSignatureFrom(c); e != nil {
		return nil, validation.New(constant.RootSignatureRefused, e)
	}

	if now.Before(c.NotBefore) || now.After(c.NotAfter) {
		return nil, validation.New(constant.RootNotValidNow)
	}

	return New(material.New(c, nil)), nil
}
