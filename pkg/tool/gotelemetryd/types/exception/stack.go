package exception

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/stack_frame"

func (e *Exception) Stack() []*stack_frame.Frame {
	var result []*stack_frame.Frame

	for _, f := range e.Frames {
		if f.Own {
			result = append(result, f)
		}
	}

	if len(result) == 0 {
		return e.Frames
	}

	return result
}
