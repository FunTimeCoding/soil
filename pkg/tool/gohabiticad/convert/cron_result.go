package convert

import (
	"github.com/funtimecoding/soil/pkg/habitica/cron"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
)

func CronResult(r *cron.Cron) *server.CronResult {
	result := &server.CronResult{
		RolledOver: r.RolledOver,
		LastCron:   r.LastCron,
	}

	if r.Old != nil {
		result.Old = statsPointer(r.Old)
	}

	if r.New != nil {
		result.New = statsPointer(r.New)
	}

	return result
}
