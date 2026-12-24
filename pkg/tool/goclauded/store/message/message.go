package message

import "time"

type Message struct {
	Identifier uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Sender     string    `gorm:"column:sender"`
	Recipient  string    `gorm:"column:recipient"`
	Body       string    `gorm:"column:body"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
}
