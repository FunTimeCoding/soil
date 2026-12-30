package issuer_reconciler

import "context"

func (r *Reconciler) Start(x context.Context) {
	r.clock.Start(x)
}
