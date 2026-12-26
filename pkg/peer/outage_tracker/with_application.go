package outage_tracker

func (r *Tracker) WithApplication() *Tracker {
	r.application = true

	return r
}
