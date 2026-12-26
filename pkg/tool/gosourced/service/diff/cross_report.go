package diff

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/diff_report"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_revision"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/module_range"
)

func (s *Service) crossReport(
	before map[string][]byte,
	after map[string][]byte,
	ranges []*module_range.Range,
) (*diff_report.Report, error) {
	from := []*symbol_revision.Revision{symbol_revision.New(before)}
	to := []*symbol_revision.Revision{symbol_revision.New(after)}

	for _, r := range ranges {
		m, _ := s.module.Module(r.Name)
		was, e := revisionFiles(m.Directory, r.Source)

		if e != nil {
			return nil, e
		}

		now, f := revisionFiles(m.Directory, r.Target)

		if f != nil {
			return nil, f
		}

		from = append(from, symbol_revision.New(was))
		to = append(to, symbol_revision.New(now))
	}

	own := []string{from[0].Module, to[0].Module}
	result := diff_report.New(
		symbol_revision.Merge(from...),
		symbol_revision.Merge(to...),
	)
	result.Modules = ranges
	result.Keep(own...)

	return result, nil
}
