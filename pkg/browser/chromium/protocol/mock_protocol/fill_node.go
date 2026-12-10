package mock_protocol

import "context"

func (p *Protocol) FillNode(
	_ context.Context,
	_ int64,
	_ string,
	_ bool,
) error {
	return nil
}
