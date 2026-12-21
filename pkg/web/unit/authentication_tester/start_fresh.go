package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strconv"
	"time"
)

func (o *Tester) StartFresh(within time.Duration) *Reply {
	o.t.Helper()

	return o.visit(
		o.Party.Target(constant.LoginPath).
			WithParameter(constant.ReturnParameter, constant.FixtureFreshPath).
			WithParameter(
				constant.MaximumAgeParameter,
				strconv.Itoa(int(within.Seconds())),
			),
	)
}
