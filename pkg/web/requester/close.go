package requester

func (r *Requester) Close() {
	r.pool.Close()
}
