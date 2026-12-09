package passkey_user

import "github.com/go-webauthn/webauthn/webauthn"

func (u *User) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}
