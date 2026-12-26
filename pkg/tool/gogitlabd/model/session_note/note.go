package session_note

import "time"

type Note struct {
	Instance   string    `gorm:"primaryKey;column:instance"`
	Identifier int64     `gorm:"primaryKey;autoIncrement:false;column:identifier"`
	Callsign   string    `gorm:"column:callsign"`
	PostTime   time.Time `gorm:"column:post_time;index"`
}
