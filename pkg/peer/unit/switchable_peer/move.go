package switchable_peer

func (p *Peer) Move(address string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.address = address
}
