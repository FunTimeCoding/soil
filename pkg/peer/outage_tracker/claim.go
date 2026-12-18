package outage_tracker

func (r *Tracker) Claim() {
	r.claimed.Store(true)
}
