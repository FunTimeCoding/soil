package outage_tracker

func (r *Tracker) Claimed() bool {
	return r.claimed.Load()
}
