package tool_call

import "time"

type Call struct {
	Identifier        uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	SessionIdentifier string    `gorm:"index;uniqueIndex:tool_call_replay;column:session_identifier"`
	CallIdentifier    string    `gorm:"uniqueIndex:tool_call_replay;column:call_identifier"`
	Tool              string    `gorm:"index;column:tool"`
	Input             string    `gorm:"column:input"`
	Failed            bool      `gorm:"column:failed"`
	CallTime          time.Time `gorm:"index;column:call_time"`
}
