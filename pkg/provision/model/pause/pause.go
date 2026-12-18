package pause

import "time"

type Pause struct {
	Identifier uint `gorm:"primaryKey;column:id"`
	CreatedAt  time.Time
	Reason     string
	End        *time.Time
}
