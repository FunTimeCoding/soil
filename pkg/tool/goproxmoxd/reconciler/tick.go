package reconciler

import "context"

func (r *Reconciler) tick(x context.Context) []error {
	r.Reconcile(x)

	return nil
}
