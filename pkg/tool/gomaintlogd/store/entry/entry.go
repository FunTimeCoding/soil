package entry

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"time"
)

type Entry struct {
	Identifier  uint        `gorm:"primarykey;column:id" json:"id"`
	Timestamp   time.Time   `json:"timestamp" gorm:"not null;index"`
	Action      string      `json:"action" gorm:"not null;type:text"`
	Actor       actor.Actor `json:"actor" gorm:"embedded"`
	ActorName   string      `json:"actor_name" gorm:"-"`
	System      string      `json:"system" gorm:"index"`
	Service     string      `json:"service" gorm:"index"`
	Description string      `json:"description" gorm:"type:text"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}
