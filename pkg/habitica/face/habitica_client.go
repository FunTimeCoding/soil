package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/cron"
	"github.com/funtimecoding/soil/pkg/habitica/gear"
	"github.com/funtimecoding/soil/pkg/habitica/request"
	"github.com/funtimecoding/soil/pkg/habitica/score"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
	"github.com/funtimecoding/soil/pkg/habitica/tag"
	"github.com/funtimecoding/soil/pkg/habitica/task"
)

type HabiticaClient interface {
	Allocate(
		x context.Context,
		stat string,
	) (*statistic.Statistic, error)
	Close()
	CreateTask(
		x context.Context,
		b *request.CreateTaskBody,
	) (*task.Task, error)
	Cron(x context.Context) (*cron.Cron, error)
	Equip(
		x context.Context,
		key string,
	) error
	Reachable(x context.Context) error
	Score(
		x context.Context,
		taskIdentifier string,
		direction string,
	) (*score.Score, error)
	Tags(x context.Context) ([]*tag.Tag, error)
	Tasks(
		x context.Context,
		taskType string,
	) ([]*task.Task, error)
	UserGear(x context.Context) (*gear.Gear, error)
	UserStats(x context.Context) (*statistic.Statistic, error)
}
