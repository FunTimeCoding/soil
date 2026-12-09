package passkey_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

func (t *Tester) publicKey() []byte {
	t.t.Helper()
	public, e := t.key.PublicKey.ECDH()
	assert.FatalOnError(t.t, e)
	point := public.Bytes()
	result, f := webauthncbor.Marshal(
		map[int64]any{
			1:  int64(webauthncose.EllipticKey),
			3:  int64(webauthncose.AlgES256),
			-1: int64(webauthncose.P256),
			-2: point[1:33],
			-3: point[33:],
		},
	)
	assert.FatalOnError(t.t, f)

	return result
}
