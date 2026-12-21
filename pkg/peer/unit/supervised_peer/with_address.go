package supervised_peer

func (p *Peer) WithAddress(a string) *Peer {
	p.address = a

	return p
}
