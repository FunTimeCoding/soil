package mock_protocol

import "context"

func (p *Protocol) Location(context.Context) (string, error) {
	return "", nil
}
