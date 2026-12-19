package fable_snapshot

import "time"

type Snapshot struct {
	Identifier uint       `gorm:"primaryKey;autoIncrement;column:identifier"`
	Percent    int        `gorm:"column:percent"`
	Reset      string     `gorm:"column:reset"`
	ResetTime  *time.Time `gorm:"column:reset_time"`
	CreateTime time.Time  `gorm:"column:create_time;autoCreateTime"`
}
