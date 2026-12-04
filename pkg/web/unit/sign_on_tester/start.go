package sign_on_tester

import "github.com/funtimecoding/soil/pkg/web/constant"

func (o *Tester) Start(returnPath string) *Reply {
	o.t.Helper()
	q := o.Party.Target(constant.SignInPath)

	if returnPath != "" {
		q.WithParameter(constant.ReturnParameter, returnPath)
	}

	return o.visit(q)
}
