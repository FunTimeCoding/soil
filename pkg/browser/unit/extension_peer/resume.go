package extension_peer

func (x *Extension) Resume() {
	x.mutex.Lock()
	defer x.mutex.Unlock()

	if x.gate != nil {
		close(x.gate)
		x.gate = nil
	}
}
