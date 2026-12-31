package gocertificate

import (
	"crypto"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"io"
)

func readKey(input io.Reader) (crypto.Signer, error) {
	if interactive(input) {
		return nil, validation.New(constant.KeyTyped)
	}

	b, e := io.ReadAll(io.LimitReader(input, constant.KeySize+1))

	if e != nil {
		return nil, e
	}

	if len(b) > constant.KeySize {
		return nil, validation.New(constant.KeyTooLong)
	}

	return text_armor.ParseKey(b)
}
