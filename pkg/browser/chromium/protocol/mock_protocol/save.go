package mock_protocol

import "context"

func (p *Protocol) Save(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}
