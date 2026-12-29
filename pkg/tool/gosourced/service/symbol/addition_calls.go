package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/parameter_propagation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/ast"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

func additionCalls(
	all []*packages.Package,
	set *token.FileSet,
	targets []*addition.Target,
	names map[string][]string,
	explicit map[string]string,
	index map[string]*types.Package,
	gaining map[*ast.FuncDecl]*addition.Target,
	p *parameter_propagation.Propagation,
	r *output.Results,
) []*addition.Call {
	var result []*addition.Call

	for _, t := range targets {
		if t.Declaration != nil {
			gaining[t.Declaration] = t
		}
	}

	for _, t := range targets {
		count := t.Function.Type().(*types.Signature).Params().Len()

		for _, reference := range resolve.FindAllReferences(all, t.Function) {
			if reference.Ident.Pos() == t.Function.Pos() {
				continue
			}

			owner, file := symbol_locator.FindOwningFile(
				all,
				reference.Ident.Pos(),
			)

			if file == nil {
				continue
			}

			path, _ := astutil.PathEnclosingInterval(
				file,
				reference.Ident.Pos(),
				reference.Ident.End(),
			)
			call := enclosingCall(path)

			if call == nil {
				concern_line.Add(
					r,
					set,
					reference.Ident.Pos(),
					constant.ConcernValueUse,
					false,
					"%s is used as a value; its signature cannot change",
					t.Function.Name(),
				)

				continue
			}

			if len(call.Args) == 1 && count > 1 {
				if _, tuple := owner.TypesInfo.TypeOf(call.Args[0]).(*types.Tuple); tuple {
					concern_line.Add(
						r,
						set,
						call.Pos(),
						constant.ConcernValueUse,
						false,
						"%s is called with a multi-value result",
						t.Function.Name(),
					)

					continue
				}
			}

			caller := enclosingDeclaration(path)
			enclosing := gaining[caller]
			chosen, qualifiers, refusal := callArgument(
				set,
				owner,
				call,
				t,
				enclosing,
				names,
				explicit,
				index,
			)

			if refusal != "" && p != nil && enclosing == nil {
				chosen = p.Propagate(t, owner, file, path, call, caller)

				if chosen == "" {
					continue
				}

				refusal = ""
			}

			if refusal != "" {
				concern_line.Add(
					r,
					set,
					call.Pos(),
					constant.ConcernValidation,
					false,
					"%s: %s",
					t.Function.Name(),
					refusal,
				)

				continue
			}

			result = append(
				result,
				addition.NewCall(t, owner, file, call, qualifiers, chosen),
			)
		}

		if !t.Family {
			checkInterfaceSatisfaction(all, set, t.Function, r)
		}
	}

	return result
}
