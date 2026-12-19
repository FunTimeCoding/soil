package authentication_session

import "time"

type AuthenticationSession struct {
	Identifier         string    `gorm:"primaryKey;column:identifier"`
	UserIdentifier     string    `gorm:"column:user_identifier"`
	UserAgent          string    `gorm:"column:user_agent"`
	Address            string    `gorm:"column:address"`
	AuthenticationTime time.Time `gorm:"column:authentication_time"`
	LastUseTime        time.Time `gorm:"column:last_use_time"`
	CreateTime         time.Time `gorm:"column:create_time;autoCreateTime"`
}
