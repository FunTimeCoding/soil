package cancelling_transport

func (t *Transport) Trips() int {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	return t.trips
}
