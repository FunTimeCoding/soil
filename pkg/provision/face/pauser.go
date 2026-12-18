package face

import "github.com/funtimecoding/soil/pkg/provision/model/pause"

type Pauser interface {
	Paused() *pause.Pause
}
