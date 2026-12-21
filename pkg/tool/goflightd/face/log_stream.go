package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
)

type LogStream interface {
	Follow(x context.Context, handle func(*event.Event) error) error
}
