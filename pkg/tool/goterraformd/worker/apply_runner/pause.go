package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"time"
)

func (r *Runner) Pause(
	x context.Context,
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	return r.provision.Pause(x, reason, end)
}
