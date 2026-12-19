package used_challenge

import "time"

type UsedChallenge struct {
	ClientIdentifier string    `gorm:"primaryKey;column:client_identifier"`
	Value            string    `gorm:"primaryKey;column:value"`
	ExpireTime       time.Time `gorm:"index;column:expire_time"`
}
