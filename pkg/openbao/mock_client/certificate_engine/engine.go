package certificate_engine

import (
	"crypto"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
)

type Engine struct {
	Key     map[string]crypto.Signer
	Issuer  []*issuer.Issuer
	Chosen  string
	Count   int
	Choices int
}
