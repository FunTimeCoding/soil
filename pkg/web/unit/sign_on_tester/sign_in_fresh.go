package sign_on_tester

import "time"

func (o *Tester) SignInFresh(within time.Duration) *Reply {
	o.t.Helper()

	return o.complete(o.StartFresh(within))
}
