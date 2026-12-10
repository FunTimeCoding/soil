package mock_protocol

import "context"

func (p *Protocol) Resource(
	_ context.Context,
	_ string,
) ([]byte, error) {
	if p.failure != nil {
		return nil, p.failure
	}

	return p.resource, nil
}
