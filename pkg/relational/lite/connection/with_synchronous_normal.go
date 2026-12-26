package connection

import "github.com/funtimecoding/soil/pkg/relational/constant"

func WithSynchronousNormal() Option {
	return func(p *parameters) {
		p.synchronous = constant.LiteSynchronousNormal
	}
}
