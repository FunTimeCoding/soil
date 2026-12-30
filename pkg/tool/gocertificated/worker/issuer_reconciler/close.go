package issuer_reconciler

func (r *Reconciler) Close() {
	r.clock.Close()
}
