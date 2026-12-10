package mock_protocol

import "context"

func (p *Protocol) ClickTrusted(
	_ context.Context,
	_ string,
) error {
	return nil
}
