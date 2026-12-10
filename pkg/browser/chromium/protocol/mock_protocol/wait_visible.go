package mock_protocol

import "context"

func (p *Protocol) WaitVisible(
	_ context.Context,
	_ string,
) error {
	return nil
}
