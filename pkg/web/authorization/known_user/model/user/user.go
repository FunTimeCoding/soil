package user

import "time"

type User struct {
	Subject string    `gorm:"primaryKey;column:subject"`
	Name    string    `gorm:"column:name"`
	SeenAt  time.Time `gorm:"column:seen_at"`
}
