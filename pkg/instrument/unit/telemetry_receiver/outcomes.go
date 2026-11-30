package telemetry_receiver

func (r *Receiver) Outcomes() []string {
	r.lock.Lock()
	defer r.lock.Unlock()

	return append([]string{}, r.outcomes...)
}
