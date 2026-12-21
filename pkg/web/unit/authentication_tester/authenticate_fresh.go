package authentication_tester

import "time"

func (o *Tester) AuthenticateFresh(within time.Duration) *Reply {
	o.t.Helper()

	return o.complete(o.StartFresh(within))
}
