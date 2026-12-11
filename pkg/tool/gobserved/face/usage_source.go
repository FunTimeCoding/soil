package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
)

type UsageSource interface {
	Usage(
		x context.Context,
		instance string,
	) ([]*usage.Usage, []*unresolved.Unresolved)
}
