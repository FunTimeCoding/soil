package issuer_reconciler

import "github.com/funtimecoding/soil/pkg/face"

func (r *Reconciler) Ticker() face.Ticker {
	return r.clock
}
