package passkey

import (
	"encoding/base64"
	"github.com/go-webauthn/webauthn/webauthn"
	"time"
)

func New(
	c *webauthn.Credential,
	domain string,
	userIdentifier string,
	name string,
	createTime time.Time,
) *Passkey {
	return &Passkey{
		Identifier:         base64.RawURLEncoding.EncodeToString(c.ID),
		Domain:             domain,
		UserIdentifier:     userIdentifier,
		Name:               name,
		PublicKey:          c.PublicKey,
		AttestationType:    c.AttestationType,
		AttestationFormat:  c.AttestationFormat,
		Transport:          joinTransport(c.Transport),
		UserPresent:        c.Flags.UserPresent,
		UserVerified:       c.Flags.UserVerified,
		BackupEligible:     c.Flags.BackupEligible,
		BackupState:        c.Flags.BackupState,
		AuthenticatorModel: c.Authenticator.AAGUID,
		SignCount:          c.Authenticator.SignCount,
		CloneWarning:       c.Authenticator.CloneWarning,
		Attachment:         string(c.Authenticator.Attachment),
		Discoverable:       c.Extensions.RK,
		CreateTime:         createTime,
		LastUseTime:        createTime,
	}
}
