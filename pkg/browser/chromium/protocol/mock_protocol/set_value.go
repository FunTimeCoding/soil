package mock_protocol

import "context"

func (p *Protocol) SetValue(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}
