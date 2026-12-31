package error_issue

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
	"time"
)

type Issue struct {
	Identifier uint                 `gorm:"primaryKey;column:id"`
	GroupKey   string               `gorm:"not null;uniqueIndex"`
	Title      string               `gorm:"not null"`
	Level      string               `gorm:"not null"`
	Service    string               `gorm:"not null;index"`
	Count      int64                `gorm:"not null"`
	FirstTime  time.Time            `gorm:"not null"`
	LastTime   time.Time            `gorm:"not null;index"`
	Report     *error_report.Report `gorm:"not null;type:text;serializer:json"`
}
