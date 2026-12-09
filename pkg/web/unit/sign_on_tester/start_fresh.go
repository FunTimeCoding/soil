package sign_on_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strconv"
	"time"
)

func (o *Tester) StartFresh(within time.Duration) *Reply {
	o.t.Helper()

	return o.visit(
		o.Party.Target(constant.SignInPath).
			WithParameter(constant.ReturnParameter, constant.FixtureFreshPath).
			WithParameter(
				constant.MaximumAgeParameter,
				strconv.Itoa(int(within.Seconds())),
			),
	)
}
