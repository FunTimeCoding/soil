package mock_protocol

import "context"

func (p *Protocol) NeedReload(
	_ context.Context,
	_ string,
) bool {
	return false
}
