package apply_runner

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"time"
)

func (r *Runner) Pause(
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	return r.provision.Pause(reason, end)
}
