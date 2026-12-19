package used_nonce

import "time"

type UsedNonce struct {
	ClientIdentifier string    `gorm:"primaryKey;column:client_identifier"`
	Value            string    `gorm:"primaryKey;column:value"`
	ExpireTime       time.Time `gorm:"index;column:expire_time"`
}
