package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
)

func (s *Service) Expiring() ([]record.Record, error) {
	return s.store.Certificates(
		certificate_filter.New().
			ExpiryCutoff(s.clock().AddDate(0, 0, constant.ExpiryHorizonDay)).
			Revoked(false),
	)
}
