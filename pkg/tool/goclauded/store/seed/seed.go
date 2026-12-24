package seed

import "time"

type Seed struct {
	Identifier  uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Name        string    `gorm:"column:name;not null"`
	Path        string    `gorm:"column:path;not null;uniqueIndex"`
	ContentHash string    `gorm:"column:content_hash;not null"`
	Content     string    `gorm:"column:content;not null"`
	Position    int       `gorm:"column:position;not null;index"`
	ModifyTime  time.Time `gorm:"column:modify_time"`
	CreateTime  time.Time `gorm:"column:create_time;autoCreateTime"`
	UpdateTime  time.Time `gorm:"column:update_time;autoUpdateTime"`
}
