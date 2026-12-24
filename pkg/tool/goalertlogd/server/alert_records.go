package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
)

func (s *Server) alertRecords(
	x context.Context,
	p server.GetAlertsParams,
) (*feed.Page[record.Record], error) {
	selectors := 0

	for _, given := range []bool{
		p.Name != nil,
		p.After != nil,
		p.Identifier != nil,
	} {
		if given {
			selectors++
		}
	}

	if selectors != 1 {
		return nil, validation.New(constant.AlertSelector)
	}

	switch {
	case p.Name != nil:
		v, e := s.service.Alerts(x, record_query.New().Name(*p.Name))

		return feed.Whole(v), e
	case p.After != nil:
		return s.service.AlertFeed(
			x,
			uint(max(*p.After, 0)),
			reader.Page(p.Limit),
		)
	}

	v, e := s.service.Alerts(
		x,
		record_query.New().Identifiers(reader.Identifiers(*p.Identifier)),
	)

	return feed.Whole(v), e
}
