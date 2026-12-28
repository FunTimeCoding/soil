package service_tester

import "github.com/funtimecoding/soil/pkg/tool/goraidd/face"

func WithClient(build func() face.Client) Option {
	return func(o *Tester) {
		o.client = build
	}
}
