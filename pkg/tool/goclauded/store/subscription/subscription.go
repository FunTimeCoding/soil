package subscription

import "time"

type Subscription struct {
	Name            string    `gorm:"primaryKey;column:name"`
	Kinds           string    `gorm:"column:kinds"`
	EventIdentifier uint      `gorm:"column:event_identifier"`
	CreateTime      time.Time `gorm:"column:create_time;autoCreateTime"`
	LastSeen        time.Time `gorm:"column:last_seen"`
}
