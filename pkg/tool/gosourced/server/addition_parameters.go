package server

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
)

func additionParameters(
	functions []server.AdditionFunction,
) ([]*addition.Parameter, error) {
	if len(functions) == 0 {
		return nil, validation.New("functions is required")
	}

	result := make([]*addition.Parameter, 0, len(functions))

	for _, f := range functions {
		p := addition.NewParameter(
			f.PackagePath,
			f.Name,
			text(f.Receiver),
			f.Parameter,
			f.Type,
			f.Position,
			f.Argument,
		).WithAlternatives(values(f.Alternatives)...)

		if e := p.Validate(); e != nil {
			return nil, e
		}

		result = append(result, p)
	}

	return result, nil
}
