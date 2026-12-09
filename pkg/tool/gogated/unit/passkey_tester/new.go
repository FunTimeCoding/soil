package passkey_tester

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	assert.FatalOnError(t, e)

	return &Tester{key: key, t: t}
}
