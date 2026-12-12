package load_failure

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"time"
)

func (e *LoadFailureError) Expected() bool {
	return time.Since(e.Touched) < constant.LoadSettled
}
