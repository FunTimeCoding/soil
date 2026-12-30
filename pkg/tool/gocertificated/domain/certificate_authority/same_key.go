package certificate_authority

import "crypto"

func sameKey(
	a crypto.PublicKey,
	b crypto.PublicKey,
) bool {
	k, okay := a.(interface{ Equal(crypto.PublicKey) bool })

	return okay && k.Equal(b)
}
