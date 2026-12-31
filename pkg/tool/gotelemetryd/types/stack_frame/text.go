package stack_frame

import (
	"fmt"
	"path"
)

func (f *Frame) Text() string {
	return fmt.Sprintf(
		"%s.%s (%s:%d)",
		f.Module,
		f.Function,
		path.Base(f.Path),
		f.Line,
	)
}
