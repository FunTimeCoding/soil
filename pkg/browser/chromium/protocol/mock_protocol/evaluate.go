package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (p *Protocol) Evaluate(
	x context.Context,
	expression string,
	out any,
) error {
	if p.failure != nil {
		return p.failure
	}

	if p.behaviour != nil {
		return p.behaviour.Evaluate(x, expression, out)
	}

	if p.evaluation == nil {
		return nil
	}

	return notation.DecodeBytes(notation.Marshal(p.evaluation), out)
}
