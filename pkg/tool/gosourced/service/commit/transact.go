package commit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/load_failure"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler"
)

func (s *Service) Transact(
	x context.Context,
	directory string,
	packagePaths []string,
	contract constant.Contract,
	dryRun bool,
	operation func(
		*view.View,
		string,
		*change_sink.Sink,
	) (*output.Results, error),
) (*output.Results, error) {
	if dryRun {
		return s.attempt(
			x,
			directory,
			packagePaths,
			contract,
			dryRun,
			operation,
		)
	}

	g, e := s.turns.Take(x, turn_scheduler.Session(x))

	if e != nil {
		return nil, e
	}

	defer g.Release()
	var moved []string
	var unloaded []string

	for range constant.CommitAttempts - 1 {
		r, f := s.attempt(
			x,
			directory,
			packagePaths,
			contract,
			dryRun,
			operation,
		)

		if failure, okay := load_failure.As(f); okay && len(unloaded) == 0 {
			unloaded = append(unloaded, failure.Package)

			continue
		}

		if f != nil {
			return nil, f
		}

		changed := ConcurrentWrites(r)

		if len(changed) == 0 {
			ReportTurn(r, g, moved, unloaded)

			return r, nil
		}

		moved = append(moved, changed...)
	}

	r, f := s.attempt(x, directory, packagePaths, contract, dryRun, operation)

	if f != nil {
		return nil, f
	}

	ReportTurn(r, g, moved, unloaded)

	return r, nil
}
