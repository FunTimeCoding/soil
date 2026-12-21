package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
)

func (r *Runner) Status(x context.Context) (*status.Status, error) {
	return r.provision.Status(x)
}
