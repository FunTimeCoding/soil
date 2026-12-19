package mute_rule

import "time"

type MuteRule struct {
	Identifier uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Reason     string    `gorm:"column:reason"`
	Message    string    `gorm:"column:message"`
	Cluster    string    `gorm:"column:cluster"`
	CreateTime time.Time `gorm:"column:create_time"`
}
