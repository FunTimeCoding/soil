package passkey_tester

import (
	"crypto/ecdsa"
	"testing"
)

type Tester struct {
	key *ecdsa.PrivateKey
	t   *testing.T
}
