package mock_protocol

import "context"

func (p *Protocol) EnterText(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}
