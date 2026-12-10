package mock_protocol

import "context"

func (p *Protocol) Body(context.Context) (string, error) {
	return "", nil
}
