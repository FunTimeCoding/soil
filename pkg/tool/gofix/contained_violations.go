package gofix

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/lint/segment"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gofix/constant"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func containedViolations(
	o *option.Fix,
	patterns []string,
	reported map[string]bool,
	faces *face.Set,
	fileSet *token.FileSet,
	loaded []*packages.Package,
	violations []Violation,
	snapshot *index.Snapshot,
	w *workspace.Workspace,
	r *output.Results,
) []Violation {
	var result []Violation

	for _, v := range violations {
		declared := fileSet.Position(v.ident.Pos())

		if !inScopes(o.Root, o.Scopes, declared.Filename) {
			continue
		}

		one := []Violation{v}
		scratch := output.NewResultsWithDirectory(o.Root)
		touched := w.Probe(
			func() {
				if anyExported(one) {
					targetedFix(
						o,
						patterns,
						reported,
						faces,
						one,
						snapshot,
						w,
						scratch,
					)

					return
				}

				applyNaming(fileSet, loaded, one, o, w, scratch, nil)
			},
		)
		var outside []string

		for _, path := range touched {
			if relative := rootRelative(o.Root, path); !lint.WithinScopes(
				relative,
				o.Scopes,
			) {
				outside = append(outside, relative)
			}
		}

		if len(outside) == 0 {
			result = append(result, v)

			continue
		}

		r.AddConcern(
			concern.NewLine(
				constant.ConcernOutsideScopes,
				fmt.Sprintf(
					constant.OutsideScopesText,
					v.ident.Name,
					segment.ReplaceSegment(v.ident.Name, v.segment, v.fix),
					join.CommaSpace(outside),
				),
				declared.Filename,
				declared.Line,
				"",
				false,
			),
		)
	}

	return result
}
