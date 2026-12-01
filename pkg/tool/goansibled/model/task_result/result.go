package task_result

import "time"

type Result struct {
	Identifier     uint `gorm:"primaryKey;column:id"`
	RunIdentifier  uint `gorm:"index"`
	Play           string
	Task           string
	TaskIdentifier string
	Notified       bool
	Host           string
	Status         string
	Changed        bool
	Start          time.Time
	End            time.Time
}
