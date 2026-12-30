package text_armor

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func ParseCertificate(b []byte) (*x509.Certificate, error) {
	block, rest := pem.Decode(b)

	if block == nil {
		return nil, validation.New(constant.CertificateNotArmored)
	}

	if block.Type != constant.CertificateBlock {
		return nil, validation.New(
			constant.CertificateBlockMismatch,
			block.Type,
			constant.CertificateBlock,
		)
	}

	if len(bytes.TrimSpace(rest)) > 0 {
		return nil, validation.New(constant.CertificateNotAlone)
	}

	c, e := x509.ParseCertificate(block.Bytes)

	if e != nil {
		return nil, validation.New(constant.CertificateUnparsable, e)
	}

	return c, nil
}
