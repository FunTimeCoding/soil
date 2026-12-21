package log_stream

import "github.com/funtimecoding/soil/pkg/face"

func (r *Reader) kill(v face.Stream) {
	if e := v.Kill(); e != nil {
		r.logger.Structured("kill log stream failed", "error", e.Error())
	}
}
