package run

import "time"

type Run struct {
	Identifier          uint      `gorm:"primaryKey;column:id"`
	CreateTime          time.Time `gorm:"autoCreateTime"`
	Scope               string
	TriggerSource       string
	DurationMillisecond int64
	Status              string
	Output              string
	ErrorOutput         string
	GitHead             string
}
