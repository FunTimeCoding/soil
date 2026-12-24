package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
)

func (s *Service) Certificates(
	x context.Context,
	f *certificate_filter.Filter,
) ([]record.Record, error) {
	if l := f.Criteria().Limit; l != nil && *l <= 0 {
		return nil, validation.New(constant.LimitNotPositive)
	}

	return s.store.Certificates(x, f)
}
