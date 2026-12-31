package text_armor

import (
	"crypto"
	"github.com/funtimecoding/soil/pkg/errors"
)

func DecodeKey(b []byte) crypto.Signer {
	result, e := ParseKey(b)
	errors.Panic(e)

	return result
}
