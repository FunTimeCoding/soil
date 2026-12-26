package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/call_replacement"
	"go/ast"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
	"strings"
)

func replacedCallSites(
	all []*packages.Package,
	set *token.FileSet,
	declaration types.Object,
	request *call_replacement.Request,
	names map[string][]string,
	explicit map[string]string,
	index map[string]*types.Package,
	r *output.Results,
) []*call_replacement.Site {
	var result []*call_replacement.Site
	seen := map[string]bool{}

	for _, p := range all {
		if p.TypesInfo == nil {
			continue
		}

		for _, file := range p.Syntax {
			filename := set.Position(file.Pos()).Filename

			if seen[filename] {
				continue
			}

			seen[filename] = true
			label := ""
			ast.Inspect(
				file,
				func(n ast.Node) bool {
					if f, okay := n.(*ast.FuncDecl); okay {
						label = f.Name.Name
					}

					call, okay := n.(*ast.CallExpr)

					if !okay ||
						!symbol_locator.SameObject(
							typeutil.Callee(p.TypesInfo, call),
							declaration,
						) {
						return true
					}

					want := p.TypesInfo.TypeOf(call)
					var reasons []string

					for _, expression := range request.Alternatives {
						t, q, e := evaluate(
							set,
							p,
							call.Pos(),
							expression,
							false,
							names,
							explicit,
							index,
						)

						if e != nil {
							reasons = append(
								reasons,
								fmt.Sprintf(
									"%s does not resolve here: %v",
									expression,
									e,
								),
							)

							continue
						}

						if want != nil && !types.AssignableTo(t, want) {
							reasons = append(
								reasons,
								fmt.Sprintf(
									"%s is %s, not %s",
									expression,
									t,
									want,
								),
							)

							continue
						}

						result = append(
							result,
							call_replacement.NewSite(
								p,
								file,
								call,
								expression,
								q,
								label,
							),
						)

						return true
					}

					concern_line.Add(
						r,
						set,
						call.Pos(),
						constant.ConcernValidation,
						request.Partial,
						"%s: no alternative resolves here: %s",
						label,
						strings.Join(reasons, "; "),
					)

					return true
				},
			)
		}
	}

	return result
}
