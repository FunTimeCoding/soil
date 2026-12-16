package server

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
)

func (s *Server) alertRecords(
	p server.GetAlertsParams,
) ([]record.Record, error) {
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
		return s.service.Alerts(*p.Name)
	case p.After != nil:
		return s.service.NewerAlerts(
			uint(max(*p.After, 0)),
			reader.Page(p.Limit),
		)
	}

	return s.service.AlertsByIdentifier(reader.Identifiers(*p.Identifier))
}
