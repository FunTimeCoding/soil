package used_challenge

import "time"

func New(
	clientIdentifier string,
	value string,
	expiresAt time.Time,
) *UsedChallenge {
	return &UsedChallenge{
		ClientIdentifier: clientIdentifier,
		Value:            value,
		ExpiresAt:        expiresAt,
	}
}
