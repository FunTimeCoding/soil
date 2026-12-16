package server

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) historyRecords(
	p server.GetHistoryParams,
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
		return nil, validation.New(constant.HistorySelector)
	}

	switch {
	case p.Name != nil:
		return s.history.ByName(*p.Name)
	case p.After != nil:
		return s.history.Newer(uint(max(*p.After, 0)), reader.Page(p.Limit))
	}

	return s.history.ByIdentifiers(reader.Identifiers(*p.Identifier))
}
