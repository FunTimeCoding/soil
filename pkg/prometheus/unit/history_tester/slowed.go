package history_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"gorm.io/gorm"
	"time"
)

func (o *Tester) Slowed(pause time.Duration) *Tester {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		o.database.Callback().Query().After("gorm:query").Register(
			"history_tester:pause",
			func(*gorm.DB) { time.Sleep(pause) },
		),
	)

	return o
}
