package passkey_user

import "github.com/go-webauthn/webauthn/webauthn"

func New(
	handle []byte,
	name string,
	credentials []webauthn.Credential,
) *User {
	return &User{handle: handle, name: name, credentials: credentials}
}
