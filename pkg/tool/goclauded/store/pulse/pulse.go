package pulse

import "time"

type Pulse struct {
	Identifier        uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	SessionIdentifier string    `gorm:"column:session_identifier"`
	Sender            string    `gorm:"column:sender"`
	Body              string    `gorm:"column:body"`
	Consumed          bool      `gorm:"column:consumed"`
	CreateTime        time.Time `gorm:"column:create_time;autoCreateTime"`
}
