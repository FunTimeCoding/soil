package status

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
)

type Status struct {
	Pause   *pause.Pause
	Head    string
	Last    *run.Run
	Running bool
	Queued  bool
}
