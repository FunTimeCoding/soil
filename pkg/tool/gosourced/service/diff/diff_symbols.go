package diff

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/diff_report"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_revision"
)

func (s *Service) DiffSymbols(
	name string,
	from string,
	to string,
) (*diff_report.Report, error) {
	m, okay := s.module.Module(name)

	if !okay {
		return nil, not_found.New(constant.ModuleKind, name)
	}

	if from == "" {
		from = gitConstant.HeadReference
	}

	before, e := revisionFiles(m.Directory, from)

	if e != nil {
		return nil, e
	}

	after, f := revisionFiles(m.Directory, to)

	if f != nil {
		return nil, f
	}

	ranges := s.companions(name, before, after, to)

	if len(ranges) == 0 {
		return diff_report.New(
			symbol_revision.New(before),
			symbol_revision.New(after),
		), nil
	}

	return s.crossReport(before, after, ranges)
}
