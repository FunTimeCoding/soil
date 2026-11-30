package argument

import "github.com/funtimecoding/soil/pkg/face"

func (i *Instance) Instrument(r face.CommandRecorder) {
	i.recorder = r
}
