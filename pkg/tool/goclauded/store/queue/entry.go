package queue

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"time"
)

type Entry struct {
	Identifier        uint              `gorm:"primaryKey;autoIncrement;column:identifier"`
	SessionIdentifier string            `gorm:"column:session_identifier"`
	Callsign          string            `gorm:"column:callsign"`
	Kind              string            `gorm:"column:kind"`
	Body              string            `gorm:"column:body"`
	MessageIdentifier *uint             `gorm:"column:message_identifier"`
	Delivery          constant.Delivery `gorm:"column:delivery"`
	Immediate         bool              `gorm:"column:immediate"`
	PromoteTime       *time.Time        `gorm:"column:promote_time"`
	Released          bool              `gorm:"column:released;not null;default:false"`
	Consumed          bool              `gorm:"column:consumed"`
	ConsumeTime       *time.Time        `gorm:"column:consume_time"`
	CreateTime        time.Time         `gorm:"column:create_time;autoCreateTime"`
}
