package passkey_tester

import (
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

func (t *Tester) Credential(identifier string) *webauthn.Credential {
	t.t.Helper()

	return &webauthn.Credential{
		ID:                []byte(identifier),
		PublicKey:         t.publicKey(),
		AttestationType:   "none",
		AttestationFormat: "none",
		Transport: []protocol.AuthenticatorTransport{
			protocol.Internal,
			protocol.Hybrid,
		},
		Flags: webauthn.CredentialFlags{
			UserPresent:    true,
			UserVerified:   true,
			BackupEligible: true,
			BackupState:    true,
		},
		Authenticator: webauthn.Authenticator{
			AAGUID:     []byte("0123456789abcdef"),
			SignCount:  3,
			Attachment: protocol.Platform,
		},
		Extensions: webauthn.CredentialExtensions{RK: new(true)},
	}
}
