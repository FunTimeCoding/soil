package passkey_user

import "github.com/go-webauthn/webauthn/webauthn"

type User struct {
	handle      []byte
	name        string
	credentials []webauthn.Credential
}
