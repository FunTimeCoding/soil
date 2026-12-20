package text_armor

import (
	"crypto/x509"
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func DecodeSigningRequest(b []byte) (*x509.CertificateRequest, error) {
	block, _ := pem.Decode(b)

	if block == nil {
		return nil, validation.New(constant.RequestNotArmored)
	}

	if block.Type != constant.SigningRequestBlock {
		return nil, validation.New(
			constant.RequestBlockMismatch,
			block.Type,
			constant.SigningRequestBlock,
		)
	}

	r, e := x509.ParseCertificateRequest(block.Bytes)

	if e != nil {
		return nil, validation.New(constant.RequestUnparsable, e)
	}

	if f := r.CheckSignature(); f != nil {
		return nil, validation.New(constant.RequestSignatureRefused, f)
	}

	return r, nil
}
