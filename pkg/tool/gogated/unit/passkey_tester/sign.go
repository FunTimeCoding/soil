package passkey_tester

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (t *Tester) Sign(
	identifier string,
	handle []byte,
	challenge string,
	origin string,
	signCount uint32,
) []byte {
	t.t.Helper()
	authenticator := authenticatorRecord(origin, 0, signCount)
	client := clientNotation("webauthn.get", challenge, origin)
	clientHash := sha256.Sum256(client)
	digest := sha256.Sum256(append(authenticator, clientHash[:]...))
	signature, e := ecdsa.SignASN1(rand.Reader, t.key, digest[:])
	assert.FatalOnError(t.t, e)
	encode := base64.RawURLEncoding.EncodeToString
	credential := encode([]byte(identifier))

	return notation.Marshal(
		map[string]any{
			"id":    credential,
			"rawId": credential,
			"type":  "public-key",
			"response": map[string]any{
				"authenticatorData": encode(authenticator),
				"clientDataJSON":    encode(client),
				"signature":         encode(signature),
				"userHandle":        encode(handle),
			},
		},
	)
}
