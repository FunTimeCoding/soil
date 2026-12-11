package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func (o *Tester) DashboardUser(name string) *user.User {
	o.t.Helper()

	return user.New(constant.DashboardUser, name).WithInstance(
		constant.FixtureInstance,
	)
}
