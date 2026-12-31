package text_armor

import (
	"bytes"
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func ParseKey(b []byte) (crypto.Signer, error) {
	block, rest := pem.Decode(b)

	if block == nil || block.Type != constant.KeyBlock {
		return nil, validation.New(constant.KeyNotArmored)
	}

	if len(bytes.TrimSpace(rest)) > 0 {
		return nil, validation.New(constant.KeyNotAlone)
	}

	k, e := x509.ParsePKCS8PrivateKey(block.Bytes)

	if e != nil {
		return nil, validation.New(constant.KeyUnparsable)
	}

	result, okay := k.(crypto.Signer)

	if !okay {
		return nil, validation.New(constant.KeyCannotSign)
	}

	return result, nil
}
