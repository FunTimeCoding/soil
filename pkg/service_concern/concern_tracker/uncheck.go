package concern_tracker

func (t *Tracker) Uncheck(
	kind string,
	source string,
	reason string,
) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.kind(kind).Reasons[source] = reason
}
