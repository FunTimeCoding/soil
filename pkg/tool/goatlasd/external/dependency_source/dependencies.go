package dependency_source

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/prometheus/common/model"
	"time"
)

func (s *Source) Dependencies(
	x context.Context,
) ([]*dependency.Dependency, error) {
	r, e := s.client.Query(x, constant.DependencyQuery, time.Now())

	if e != nil {
		return nil, e
	}

	v, okay := r.Value.(model.Vector)

	if !okay {
		return nil, fmt.Errorf(
			"%s: answered %s, not a vector",
			constant.DependencyQuery,
			r.Value.Type(),
		)
	}

	return FromVector(v), nil
}
