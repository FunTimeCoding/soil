package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
	"time"
)

type Control interface {
	Status(x context.Context) (*status.Status, error)
	Pause(x context.Context, reason string, end *time.Time) (*pause.Pause, error)
	Resume(x context.Context) error
}
