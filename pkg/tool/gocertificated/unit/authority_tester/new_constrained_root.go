package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
	"time"
)

func NewConstrainedRoot(c *name_constraint.Constraint) *certificate_authority.Authority {
	result, e := certificate_authority.NewRoot(
		NewRootName(),
		c,
		constant.RootValidityYear,
		time.Now(),
	)
	errors.Panic(e)

	return result
}
