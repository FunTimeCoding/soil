package certificate_authority

import (
	"crypto"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func (a *Authority) AddKey(k crypto.Signer) (*Authority, error) {
	if !sameKey(k.Public(), a.material.Certificate.PublicKey) {
		return nil, validation.New(constant.KeyOtherAuthority)
	}

	return New(material.New(a.material.Certificate, k)), nil
}
