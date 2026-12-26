package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) addParametersBody(
	v *view.View,
	directory string,
	additions []*addition.Parameter,
	imports []string,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	var paths []string

	for _, a := range additions {
		paths = append(paths, a.PackagePath)
	}

	all, set, e := v.DependentPackages(directory, paths...)

	if e != nil {
		return nil, e
	}

	if widensInterface(all, additions) {
		all, set, e = v.Whole(directory, paths...)

		if e != nil {
			return nil, e
		}
	}

	var sources []string

	for _, a := range additions {
		sources = append(sources, a.Type, a.Argument)
	}

	typing := extendGraph(v, directory, all, sources, imports)
	index := packageIndex(all, typing)
	explicit, f := importQualifiers(imports, index)

	if f != nil {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, f.Error(), "", false),
		)

		return r, nil
	}

	names := symbol_locator.PackageNames(typing)
	targets := additionTargets(
		v.Snapshot(directory),
		all,
		set,
		additions,
		names,
		explicit,
		index,
		r,
	)

	if commit.HasUnfixed(r) {
		return r, nil
	}

	calls := additionCalls(all, set, targets, names, explicit, index, r)

	if commit.HasUnfixed(r) {
		return r, nil
	}

	decorations := syntax_decoration.NewSet()
	e = applyAdditions(set, decorations, targets, calls, r)

	if e != nil {
		return nil, e
	}

	e = syntax_decoration.Restore(decorations, resolve.NewNames(all), nil, out)

	if e != nil {
		return nil, e
	}

	return r, nil
}
