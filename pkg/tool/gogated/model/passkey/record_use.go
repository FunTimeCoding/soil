package passkey

import (
	"github.com/go-webauthn/webauthn/webauthn"
	"time"
)

func (p *Passkey) RecordUse(
	c *webauthn.Credential,
	useTime time.Time,
) {
	p.UserPresent = c.Flags.UserPresent
	p.UserVerified = c.Flags.UserVerified
	p.BackupEligible = c.Flags.BackupEligible
	p.BackupState = c.Flags.BackupState
	p.SignCount = c.Authenticator.SignCount
	p.CloneWarning = c.Authenticator.CloneWarning
	p.LastUseTime = useTime
}
