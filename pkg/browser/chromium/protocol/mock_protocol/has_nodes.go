package mock_protocol

import "context"

func (p *Protocol) HasNodes(
	_ context.Context,
	_ string,
) (bool, error) {
	return false, nil
}
