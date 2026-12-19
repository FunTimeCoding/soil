package login_session

import "time"

type LoginSession struct {
	Identifier       string    `gorm:"primaryKey;column:identifier"`
	AuthorizeRequest string    `gorm:"column:authorize_request"`
	PasskeyChallenge string    `gorm:"column:passkey_challenge"`
	CreateTime       time.Time `gorm:"column:create_time;autoCreateTime"`
}
