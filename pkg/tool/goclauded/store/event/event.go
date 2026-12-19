package event

import "time"

type Event struct {
	Identifier        uint              `gorm:"primaryKey;autoIncrement;column:identifier"`
	SessionIdentifier string            `gorm:"column:session_identifier"`
	Kind              string            `gorm:"column:kind"`
	Actor             string            `gorm:"column:actor"`
	CreateTime        time.Time         `gorm:"column:create_time;autoCreateTime"`
	Metadata          map[string]string `gorm:"-"`
}
