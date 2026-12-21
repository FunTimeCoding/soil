package extension_peer

func (x *Extension) Pause() {
	x.mutex.Lock()
	defer x.mutex.Unlock()
	x.gate = make(chan struct{})
}
