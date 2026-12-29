package raid

import "time"

type Raid struct {
	Identifier uint `gorm:"primaryKey;column:id"`
	Name       string
	Date       time.Time
	Automatic  bool      `gorm:"not null;default:false"`
	Running    bool      `gorm:"not null;default:false"`
	CreateTime time.Time `gorm:"autoCreateTime"`
}
