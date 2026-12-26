package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/field_chain"
	"go/ast"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"maps"
)

func fieldReadSites(
	all []*packages.Package,
	set *token.FileSet,
	field *types.Var,
	signature *types.Signature,
	request *field_chain.Request,
	names map[string][]string,
	explicit map[string]string,
	index map[string]*types.Package,
	r *output.Results,
) []*field_chain.Site {
	var result []*field_chain.Site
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
			var stack []ast.Node
			label := ""
			ast.Inspect(
				file,
				func(n ast.Node) bool {
					if n == nil {
						stack = stack[:len(stack)-1]

						return true
					}

					stack = append(stack, n)

					if f, okay := n.(*ast.FuncDecl); okay {
						label = f.Name.Name
					}

					read, okay := n.(*ast.SelectorExpr)

					if !okay {
						return true
					}

					selection := p.TypesInfo.Selections[read]

					if selection == nil ||
						selection.Kind() != types.FieldVal ||
						!symbol_locator.SameObject(selection.Obj(), field) {
						return true
					}

					switch fieldUse(stack, request.Method) {
					case constant.FieldWritten:
						return true
					case constant.FieldChained:
						concern_line.Add(
							r,
							set,
							read.Pos(),
							constant.ConcernChained,
							true,
							"%s: already chained",
							label,
						)

						return true
					case constant.FieldAddressed:
						concern_line.Add(
							r,
							set,
							read.Pos(),
							constant.ConcernValidation,
							false,
							"%s: the field's address is taken; chain it by hand",
							label,
						)

						return true
					}

					qualifiers := map[string]string{}

					for i, argument := range request.Arguments {
						t, q, e := evaluate(
							set,
							p,
							read.Pos(),
							argument,
							false,
							names,
							explicit,
							index,
						)

						if e != nil {
							concern_line.Add(
								r,
								set,
								read.Pos(),
								constant.ConcernValidation,
								false,
								"%s: argument %s does not resolve here: %v",
								label,
								argument,
								e,
							)

							return true
						}

						parameter := signature.Params().At(i).Type()

						if !types.AssignableTo(t, parameter) {
							concern_line.Add(
								r,
								set,
								read.Pos(),
								constant.ConcernValidation,
								false,
								"%s: argument %s is %s, not %s",
								label,
								argument,
								t,
								parameter,
							)

							return true
						}

						maps.Copy(qualifiers, q)
					}

					result = append(
						result,
						field_chain.NewSite(p, file, read, qualifiers, label),
					)

					return true
				},
			)
		}
	}

	return result
}
