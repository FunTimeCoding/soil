package used_nonce

import "time"

func New(
	clientIdentifier string,
	value string,
	expireTime time.Time,
) *UsedNonce {
	return &UsedNonce{
		ClientIdentifier: clientIdentifier,
		Value:            value,
		ExpireTime:       expireTime,
	}
}
