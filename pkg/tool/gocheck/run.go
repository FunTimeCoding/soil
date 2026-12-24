package gocheck

import (
	"context"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/lint/reach"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/types/check_result"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"slices"
)

func Run(x context.Context, o *option.Check) (*check_result.Result, error) {
	if f := refused(o); f != nil {
		return nil, f
	}

	result := check_result.New(o.Root)
	patterns := []string{goModConstant.AllPackages}
	var scopes []string
	var graph *module_graph.Graph

	if len(o.Paths) > 0 {
		patterns = reach.PathPackages(o.Root, o.Paths)
		scopes = o.Paths
	}

	if o.Transcript != "" {
		r, announcement, e := reached(x, o)

		if e != nil {
			return nil, e
		}

		result.Announcement = announcement

		if len(r.Packages) == 0 && len(r.Documents) == 0 {
			result.Unchanged = true

			return result, nil
		}

		patterns = r.Packages
		scopes = slices.Concat(r.Packages, r.Documents)
		graph = r.Graph
	}

	replacing := o.Inventory.Replacing(o.Root)
	fixes := layer.Child(
		layer.New(o.Trees, slices.Concat([]string{o.Root}, replacing)...),
	)
	result.Sections = append(result.Sections, golintStage(x, o, scopes, fixes))
	result.Sections = append(result.Sections, goauditStage(o)...)
	top := fixes

	if len(patterns) > 0 {
		var typed []*output.Results
		top, typed, result.Checked = typedStages(o, patterns, fixes, graph)
		result.Sections = append(result.Sections, typed...)
	}

	finishStack(o, top, result)

	if len(o.Paths) > 0 {
		keepGiven(result, o.Paths)
	}

	return result, nil
}
