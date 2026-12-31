package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
)

func rootConstraint(
	domain []string,
	address []string,
) (*name_constraint.Constraint, error) {
	if len(domain) > 0 {
		return name_constraint.Parse(domain, address)
	}

	if len(address) > 0 {
		return nil, validation.New(
			"a root constrained to addresses names its permitted domains too",
		)
	}

	return nil, nil
}
