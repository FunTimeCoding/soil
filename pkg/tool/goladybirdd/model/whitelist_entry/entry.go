package whitelist_entry

import "time"

type Entry struct {
	Identifier uint      `gorm:"primaryKey;column:id"`
	Domain     string    `gorm:"not null;uniqueIndex"`
	CreateTime time.Time `gorm:"autoCreateTime"`
}
