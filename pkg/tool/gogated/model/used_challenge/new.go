package used_challenge

import "time"

func New(
	clientIdentifier string,
	value string,
	expireTime time.Time,
) *UsedChallenge {
	return &UsedChallenge{
		ClientIdentifier: clientIdentifier,
		Value:            value,
		ExpireTime:       expireTime,
	}
}
