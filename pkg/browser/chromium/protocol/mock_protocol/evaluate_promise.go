package mock_protocol

import "context"

func (p *Protocol) EvaluatePromise(
	_ context.Context,
	_ string,
	_ any,
) error {
	return nil
}
