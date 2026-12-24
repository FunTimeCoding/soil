package decision_queue_tester

func (o *Tester) Pulsed(session string) []string {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	return o.pulses[session]
}
