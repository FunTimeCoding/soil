package reconciler

func (r *Reconciler) Close() {
	r.clock.Close()
}
