package record

import "time"

type Raid struct {
	Identifier uint `gorm:"column:id"`
	Name       string
	Date       time.Time
	Running    bool
	Fights     int
	Players    int
}
