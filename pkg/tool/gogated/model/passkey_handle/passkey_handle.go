package passkey_handle

import "time"

type PasskeyHandle struct {
	UserIdentifier string    `gorm:"primaryKey;column:user_identifier"`
	Domain         string    `gorm:"primaryKey;column:domain;uniqueIndex:passkey_handle_domain_handle,priority:1"`
	Handle         []byte    `gorm:"column:handle;uniqueIndex:passkey_handle_domain_handle,priority:2"`
	CreateTime     time.Time `gorm:"column:create_time;autoCreateTime"`
}
