package mock_protocol

import "context"

func (p *Protocol) Screenshot(context.Context) ([]byte, error) {
	return nil, nil
}
