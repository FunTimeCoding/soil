package mock_protocol

func (p *Protocol) Resource(_ string) ([]byte, error) {
	if p.failure != nil {
		return nil, p.failure
	}

	return p.resource, nil
}
