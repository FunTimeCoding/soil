package alert_tester

import "github.com/funtimecoding/soil/pkg/tool/gobserved/face"

func WithKnownUsers(k face.KnownUsers) Option {
	return func(o *Tester) {
		o.known = k
	}
}
