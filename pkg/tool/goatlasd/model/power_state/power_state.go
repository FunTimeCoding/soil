package power_state

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"time"
)

type PowerState struct {
	Identifier              uint      `gorm:"primaryKey;column:identifier"`
	State                   string    `gorm:"column:state"`
	StartTime               time.Time `gorm:"column:start_time"`
	attribution.Attribution `gorm:"embedded"`
}
