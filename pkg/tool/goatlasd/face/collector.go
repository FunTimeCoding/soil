package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

type Collector interface {
	Source() string
	Collect(
		q context.Context,
		s *host_index.Index,
	) ([]*workload.Workload, error)
}
