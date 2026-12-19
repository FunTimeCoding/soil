package click

import "time"

type Click struct {
	Identifier uint      `gorm:"primaryKey;column:id"`
	Label      string    `gorm:"not null;index"`
	CreateTime time.Time `gorm:"index;column:create_time;autoCreateTime"`
}
