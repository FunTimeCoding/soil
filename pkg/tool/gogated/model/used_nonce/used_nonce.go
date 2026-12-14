package used_nonce

import "time"

type UsedNonce struct {
	ClientIdentifier string    `gorm:"primaryKey;column:client_identifier"`
	Value            string    `gorm:"primaryKey;column:value"`
	ExpiresAt        time.Time `gorm:"index;column:expires_at"`
}
