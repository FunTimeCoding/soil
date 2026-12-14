package strip

import (
	"github.com/funtimecoding/soil/pkg/web/component/strip/span"
	"time"
)

type Strip struct {
	start time.Time
	end   time.Time
	spans []*span.Span
}
