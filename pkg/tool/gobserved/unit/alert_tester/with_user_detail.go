package alert_tester

import "github.com/funtimecoding/soil/pkg/tool/gobserved/face"

func WithUserDetail(u face.UserDetail) Option {
	return func(o *Tester) {
		o.userDetail = u
	}
}
