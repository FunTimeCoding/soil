package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
)

func NewDomainConstraint() *name_constraint.Constraint {
	result := name_constraint.New()
	result.PermittedDomain = []string{constant.FixtureDomain}

	return result
}
