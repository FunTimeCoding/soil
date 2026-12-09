package flow_tester

import "github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"

func (o *Tester) Base() *base.Server {
	return o.server
}
