package show

import "github.com/funtimecoding/soil/pkg/system/constant"

func (r *Result) Failed() bool {
	return r.ActiveState == constant.SystemdFailedState
}
