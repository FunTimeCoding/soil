package passkey_tester

import (
	"encoding/base64"
	"encoding/binary"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
)

func (t *Tester) Register(
	identifier string,
	challenge string,
	origin string,
) []byte {
	t.t.Helper()
	authenticator := authenticatorRecord(
		origin,
		protocol.FlagAttestedCredentialData,
		0,
	)
	authenticator = append(authenticator, make([]byte, 16)...)
	authenticator = binary.BigEndian.AppendUint16(
		authenticator,
		uint16(len(identifier)),
	)
	authenticator = append(authenticator, identifier...)
	authenticator = append(authenticator, t.publicKey()...)
	attestation, e := webauthncbor.Marshal(
		map[string]any{
			"fmt":      "none",
			"attStmt":  map[string]any{},
			"authData": authenticator,
		},
	)
	assert.FatalOnError(t.t, e)
	encode := base64.RawURLEncoding.EncodeToString
	credential := encode([]byte(identifier))

	return notation.Marshal(
		map[string]any{
			"id":    credential,
			"rawId": credential,
			"type":  "public-key",
			"response": map[string]any{
				"attestationObject": encode(attestation),
				"clientDataJSON": encode(
					clientNotation("webauthn.create", challenge, origin),
				),
				"transports": []string{"internal", "hybrid"},
			},
			"clientExtensionResults": map[string]any{
				"credProps": map[string]any{"rk": true},
			},
			"authenticatorAttachment": "platform",
		},
	)
}
