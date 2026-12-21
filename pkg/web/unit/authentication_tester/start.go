package authentication_tester

import "github.com/funtimecoding/soil/pkg/web/constant"

func (o *Tester) Start(returnPath string) *Reply {
	o.t.Helper()
	q := o.Party.Target(constant.LoginPath)

	if returnPath != "" {
		q.WithParameter(constant.ReturnParameter, returnPath)
	}

	return o.visit(q)
}
