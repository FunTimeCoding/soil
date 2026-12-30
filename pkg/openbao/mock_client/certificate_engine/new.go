package certificate_engine

import "crypto"

func New() *Engine {
	return &Engine{Key: map[string]crypto.Signer{}}
}
