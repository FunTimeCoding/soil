package commit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
)

func (s *Service) attempt(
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
	v := s.workspace.Refresh()
	candidates := []string{directory}

	if len(packagePaths) > 0 {
		candidates = append(candidates, s.inventory.Replacing(directory)...)
	}

	l := layer.New(s.workspace.Trees(), candidates...)
	roots := []string{directory}
	var captures []*change_sink.Sink
	var reached []*concern.Concern

	for _, other := range s.reaching(v, directory, packagePaths) {
		capture := change_sink.New(other, l)
		r, e := operation(v, other, capture)

		if e != nil {
			return nil, e
		}

		if HasUnfixed(r) {
			refused := output.NewResults(directory)

			for _, c := range RebaseConcerns(other, r) {
				refused.AddConcern(c)
			}

			return refused, nil
		}

		for _, c := range RebaseConcerns(other, r) {
			if system.Encloses(other, c.Path) {
				reached = append(reached, c)
			}
		}

		roots = append(roots, other)
		captures = append(captures, capture)
	}

	out := change_sink.New(directory, l)
	r, e := operation(v, directory, out)

	if e != nil || HasUnfixed(r) {
		return r, e
	}

	if dropped := out.Dropped(); len(dropped) > 0 {
		return RefuseForeign(directory, dropped), nil
	}

	for _, c := range reached {
		r.AddConcern(c)
	}

	outs := s.retargetDocuments(
		x,
		directory,
		l,
		append([]*change_sink.Sink{out}, captures...),
		r,
	)

	if contract == constant.CompilingTree {
		if refused := s.compiles(v, l, directory, roots); refused != nil {
			return refused, nil
		}
	}

	if dryRun {
		s.retargetMemories(x, outs, true, r)
		r.MarkPlanned()

		return r, nil
	}

	committed, e := s.commit(v, l, directory, roots, packagePaths, outs, r)

	if e != nil || HasUnfixed(committed) {
		return committed, e
	}

	s.retargetMemories(context.WithoutCancel(x), outs, false, committed)

	return committed, nil
}
