package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"
)

type Holders interface {
	Holding(
		x context.Context,
		paths ...string,
	) ([]*holder.Holder, error)
}
