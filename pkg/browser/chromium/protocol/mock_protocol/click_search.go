package mock_protocol

import "context"

func (p *Protocol) ClickSearch(
	_ context.Context,
	_ string,
) error {
	return nil
}
