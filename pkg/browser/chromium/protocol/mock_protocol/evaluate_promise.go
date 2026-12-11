package mock_protocol

import "context"

func (p *Protocol) EvaluatePromise(
	x context.Context,
	expression string,
	out any,
) error {
	if p.behaviour != nil {
		return p.behaviour.EvaluatePromise(x, expression, out)
	}

	return nil
}
