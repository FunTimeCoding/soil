package mock_protocol

func (p *Protocol) SetFailure(e error) {
	p.failure = e
}
