package passkey

import "encoding/base64"

func Matching(
	v []*Passkey,
	credential []byte,
) *Passkey {
	identifier := base64.RawURLEncoding.EncodeToString(credential)

	for _, p := range v {
		if p.Identifier == identifier {
			return p
		}
	}

	return nil
}
