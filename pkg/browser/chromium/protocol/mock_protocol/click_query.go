package mock_protocol

import "context"

func (p *Protocol) ClickQuery(
	_ context.Context,
	_ string,
) error {
	return nil
}
