package switchable_peer

func (p *Peer) Address() string {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return p.address
}
