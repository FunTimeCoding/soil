package mock_protocol

import "context"

func (p *Protocol) ClickNode(
	_ context.Context,
	_ int64,
) error {
	return nil
}
