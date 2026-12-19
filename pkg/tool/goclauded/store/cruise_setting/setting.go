package cruise_setting

import "time"

type Setting struct {
	Identifier        uint           `gorm:"primaryKey;autoIncrement;column:identifier"`
	SessionIdentifier string         `gorm:"uniqueIndex;column:session_identifier"`
	Grace             *time.Duration `gorm:"column:grace"`
	Woken             int            `gorm:"column:woken;not null;default:0"`
	WakeTime          *time.Time     `gorm:"column:wake_time"`
	UpdateTime        time.Time      `gorm:"column:update_time;autoUpdateTime"`
}
