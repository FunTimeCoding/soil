package used_nonce

import "time"

func New(
	clientIdentifier string,
	value string,
	expiresAt time.Time,
) *UsedNonce {
	return &UsedNonce{
		ClientIdentifier: clientIdentifier,
		Value:            value,
		ExpiresAt:        expiresAt,
	}
}
