package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/identifier"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/rename_plan"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/symbol_rename"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"path/filepath"
)

func (s *Service) renameBody(
	v *view.View,
	directory string,
	packagePath string,
	renames []*symbol_rename.Rename,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	all, set, e := v.ReferenceLoad(
		directory,
		packagePath,
		"",
		func(
			loaded []*packages.Package,
			_ *token.FileSet,
		) []types.Object {
			var result []types.Object

			for _, n := range renames {
				d, _, f := symbol_locator.FindDeclaration(
					loaded,
					packagePath,
					n.OldName,
					n.Receiver,
				)

				if f == nil {
					result = append(result, d)
				}
			}

			return result
		},
	)

	if e != nil {
		return nil, e
	}

	if renamesFamily(all, packagePath, renames) {
		all, set, e = v.Whole(directory, packagePath)

		if e != nil {
			return nil, e
		}
	}

	snapshot := v.Snapshot(directory)
	var planned []*rename_plan.Plan

	for _, n := range renames {
		d, _, f := symbol_locator.FindDeclaration(
			all,
			packagePath,
			n.OldName,
			n.Receiver,
		)

		if f == nil && isInterfaceMethod(d) {
			planned = append(
				planned,
				planFamily(snapshot, all, set, d.(*types.Func), n, r)...,
			)

			continue
		}

		if p := checkRename(snapshot, all, set, packagePath, n, r); p != nil {
			planned = append(planned, p)
		}
	}

	if commit.HasUnfixed(r) {
		return r, nil
	}

	decorations := syntax_decoration.NewSet()

	for _, p := range planned {
		if f := renameReferences(decorations, all, set, p, r); f != nil {
			return nil, f
		}
	}

	e = syntax_decoration.Restore(decorations, resolve.NewNames(all), nil, out)

	if e != nil {
		return nil, e
	}

	for _, p := range planned {
		renameFollow(set, all, p.Declaration, p.Rename.NewName, out, r)
		declaring := filepath.Dir(set.Position(p.Declaration.Pos()).Filename)
		out.Resymbol(
			declaring,
			identifier.MemberName(p.Rename.Receiver, p.Rename.OldName),
			declaring,
			identifier.MemberName(p.Rename.Receiver, p.Rename.NewName),
		)
	}

	return r, nil
}
