package issuer_reconciler

import "context"

func (r *Reconciler) Poll(x context.Context) {
	r.clock.Poll(x)
}
