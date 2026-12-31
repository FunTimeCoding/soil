package concern_tracker

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker/concern_kind"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"time"
)

func WithKind(
	name string,
	minimumAge time.Duration,
	sources ...string,
) Option {
	if len(sources) == 0 {
		sources = []string{constant.EmptySource}
	}

	return func(t *Tracker) {
		t.kinds = append(t.kinds, concern_kind.New(name, minimumAge, sources))
	}
}
