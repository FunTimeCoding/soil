package mock_protocol

import "context"

func (p *Protocol) Outer(
	_ context.Context,
	_ string,
) (string, error) {
	return "", nil
}
