package user

import "time"

type User struct {
	Identifier          string    `gorm:"primaryKey;column:identifier"`
	Mail                string    `gorm:"uniqueIndex;column:mail"`
	PasswordHash        string    `gorm:"column:password_hash"`
	Source              string    `gorm:"column:source;default:local"`
	DirectoryIdentifier *string   `gorm:"uniqueIndex;column:directory_identifier"`
	Account             string    `gorm:"column:account"`
	Name                string    `gorm:"column:name"`
	CreateTime          time.Time `gorm:"column:create_time;autoCreateTime"`
	UpdateTime          time.Time `gorm:"column:update_time;autoUpdateTime"`
}
