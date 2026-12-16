package show

import "github.com/funtimecoding/soil/pkg/system/constant"

func (r *Result) Known() bool {
	return r.LoadState != constant.SystemdNotFound
}
