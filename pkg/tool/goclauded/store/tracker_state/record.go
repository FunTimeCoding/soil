package tracker_state

import "time"

type Record struct {
	Identifier string    `gorm:"primaryKey;column:identifier"`
	Payload    string    `gorm:"column:payload"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime"`
}
