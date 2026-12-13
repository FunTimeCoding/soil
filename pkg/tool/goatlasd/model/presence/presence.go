package presence

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"time"
)

type Presence struct {
	Identifier              uint      `gorm:"primaryKey;column:identifier"`
	State                   string    `gorm:"column:state"`
	Since                   time.Time `gorm:"column:since"`
	attribution.Attribution `gorm:"embedded"`
}
