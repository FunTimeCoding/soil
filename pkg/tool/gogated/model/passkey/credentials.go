package passkey

import "github.com/go-webauthn/webauthn/webauthn"

func Credentials(v []*Passkey) []webauthn.Credential {
	var result []webauthn.Credential

	for _, p := range v {
		result = append(result, p.Credential())
	}

	return result
}
