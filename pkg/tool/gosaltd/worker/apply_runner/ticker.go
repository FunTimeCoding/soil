package apply_runner

import "github.com/funtimecoding/soil/pkg/face"

func (r *Runner) Ticker() face.Ticker {
	return r.keyClock
}
