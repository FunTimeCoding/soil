package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
)

func (s *Service) StoreSize(
	x context.Context,
	instance string,
) (int64, error) {
	if _, e := s.find(instance); e != nil {
		return 0, e
	}

	p, f := s.pool.Client(instance)

	if f != nil {
		return 0, f
	}

	v, g := p.Guarded(x, plain, constant.DatabaseSizeQuery)

	if g != nil {
		return 0, g
	}

	if len(v.Rows) != 1 || len(v.Rows[0]) != 1 {
		return 0, unexpected.Format(constant.SizeUnreadable, instance, v.Rows)
	}

	result, okay := v.Rows[0][0].(int64)

	if !okay {
		return 0, unexpected.Format(
			constant.SizeUnreadable,
			instance,
			v.Rows[0][0],
		)
	}

	return result, nil
}
