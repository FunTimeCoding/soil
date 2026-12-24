package pause

import "time"

type Pause struct {
	Identifier uint      `gorm:"primaryKey;column:id"`
	Start      time.Time `gorm:"autoCreateTime"`
	Reason     string
	End        *time.Time
}
