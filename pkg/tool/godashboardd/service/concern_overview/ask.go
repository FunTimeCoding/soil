package concern_overview

import (
	"context"
	"fmt"
	serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
	"github.com/prometheus/common/model"
)

func (s *Service) ask(
	x context.Context,
	b *concern_board.Board,
	address string,
	samples []*model.Sample,
) {
	y, cancel := context.WithTimeout(x, constant.ConcernTimeout)
	defer cancel()
	r, e := s.concern.Report(y, address)
	service := string(samples[0].Metric[constant.JobLabel])

	if e != nil {
		for _, v := range samples {
			b.Card(
				service,
				string(v.Metric[serviceConcernConstant.KindLabel]),
			).Reason = fmt.Sprintf(constant.UnaskedFormat, e)
		}

		return
	}

	for _, v := range r.Concerns {
		c := b.Card(service, v.Kind)
		c.Page = r.Page
		c.Concerns = append(c.Concerns, v)
	}

	for kind, reason := range r.Unchecked {
		b.Card(service, kind).Reason = fmt.Sprintf(
			constant.UncheckedFormat,
			reason,
		)
	}
}
