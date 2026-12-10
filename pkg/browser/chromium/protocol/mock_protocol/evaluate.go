package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (p *Protocol) Evaluate(
	_ context.Context,
	_ string,
	out any,
) error {
	if p.failure != nil {
		return p.failure
	}

	if p.evaluation == nil {
		return nil
	}

	return notation.DecodeBytes(notation.Marshal(p.evaluation), out)
}
