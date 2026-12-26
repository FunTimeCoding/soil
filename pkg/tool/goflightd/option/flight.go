package option

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Flight struct {
	option.Web
	Metric          option.Web
	PostgresLocator string
	LitePath        string
	Predicate       string
	Retention       time.Duration
	Clock           func() time.Time
	Command         func(x context.Context, s ...string) (string, error)
	Stream          func(x context.Context, s ...string) face.Stream
}
