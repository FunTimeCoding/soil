package signing_key

import "time"

type SigningKey struct {
	Identifier string    `gorm:"primaryKey;column:identifier"`
	PrivateKey string    `gorm:"column:private_key"`
	PublicKey  string    `gorm:"column:public_key"`
	Algorithm  string    `gorm:"column:algorithm"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
}
