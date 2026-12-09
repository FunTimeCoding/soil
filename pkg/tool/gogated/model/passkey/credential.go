package passkey

import (
	"encoding/base64"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

func (p *Passkey) Credential() webauthn.Credential {
	identifier, e := base64.RawURLEncoding.DecodeString(p.Identifier)
	errors.PanicOnError(e)

	return webauthn.Credential{
		ID:                identifier,
		PublicKey:         p.PublicKey,
		AttestationType:   p.AttestationType,
		AttestationFormat: p.AttestationFormat,
		Transport:         splitTransport(p.Transport),
		Flags: webauthn.CredentialFlags{
			UserPresent:    p.UserPresent,
			UserVerified:   p.UserVerified,
			BackupEligible: p.BackupEligible,
			BackupState:    p.BackupState,
		},
		Authenticator: webauthn.Authenticator{
			AAGUID:       p.AuthenticatorModel,
			SignCount:    p.SignCount,
			CloneWarning: p.CloneWarning,
			Attachment:   protocol.AuthenticatorAttachment(p.Attachment),
		},
		Extensions: webauthn.CredentialExtensions{RK: p.Discoverable},
	}
}
