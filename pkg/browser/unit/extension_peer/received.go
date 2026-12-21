package extension_peer

func (x *Extension) Received() int {
	x.mutex.Lock()
	defer x.mutex.Unlock()

	return x.received
}
