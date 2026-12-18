package face

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
	"time"
)

type Control interface {
	Status() (*status.Status, error)
	Pause(reason string, end *time.Time) (*pause.Pause, error)
	Resume() error
}
