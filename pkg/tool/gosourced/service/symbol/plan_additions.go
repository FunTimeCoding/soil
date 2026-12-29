package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/addition_plan"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/parameter_propagation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"go/ast"
)

func (s *Service) planAdditions(
	v *view.View,
	directory string,
	additions []*addition.Parameter,
	imports []string,
	scope *package_scope.Scope,
) (*addition_plan.Plan, *output.Results, error) {
	r := output.NewResults(directory)
	var paths []string

	for _, a := range additions {
		paths = append(paths, a.PackagePath)
	}

	all, set, e := v.DependentPackages(directory, paths...)

	if e != nil {
		return nil, nil, e
	}

	if widensInterface(all, additions) {
		all, set, e = v.Whole(directory, paths...)

		if e != nil {
			return nil, nil, e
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

		return nil, r, nil
	}

	names := symbol_locator.PackageNames(typing)
	plan := addition_plan.New(all, set)
	gaining := map[*ast.FuncDecl]*addition.Target{}
	var p *parameter_propagation.Propagation

	if scope != nil {
		p = parameter_propagation.New(set, scope, r)
	}

	for next := additions; len(next) > 0; {
		targets := additionTargets(
			v.Snapshot(directory),
			all,
			set,
			next,
			names,
			explicit,
			index,
			r,
		)

		if p == nil && commit.HasUnfixed(r) {
			return nil, r, nil
		}

		plan.Targets = append(plan.Targets, targets...)
		plan.Calls = append(
			plan.Calls,
			additionCalls(
				all,
				set,
				targets,
				names,
				explicit,
				index,
				gaining,
				p,
				r,
			)...,
		)
		next = nil

		if p != nil {
			next = p.Drain()
		}
	}

	return plan, r, nil
}
