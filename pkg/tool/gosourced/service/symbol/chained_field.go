package symbol

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/field_chain"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func chainedField(
	all []*packages.Package,
	request *field_chain.Request,
) (*types.Var, *types.Signature, error) {
	for _, p := range all {
		if p.PkgPath != request.PackagePath || p.Types == nil {
			continue
		}

		name, okay := p.Types.Scope().Lookup(request.Type).(*types.TypeName)

		if !okay {
			continue
		}

		structure, okay := name.Type().Underlying().(*types.Struct)

		if !okay {
			return nil, nil, validation.New("%s is not a struct", request.Type)
		}

		for field := range structure.Fields() {
			if field.Name() != request.Field {
				continue
			}

			method, _, _ := types.LookupFieldOrMethod(
				field.Type(),
				true,
				p.Types,
				request.Method,
			)
			f, okay := method.(*types.Func)

			if !okay {
				return nil, nil, validation.New(
					"%s has no method %s",
					field.Type(),
					request.Method,
				)
			}

			signature := f.Type().(*types.Signature)
			results := signature.Results()

			if results.Len() != 1 ||
				!types.Identical(results.At(0).Type(), field.Type()) {
				return nil, nil, validation.New(
					"%s returns %s, not %s, so a chained read would change its type",
					request.Method,
					results,
					field.Type(),
				)
			}

			if signature.Variadic() ||
				signature.Params().Len() != len(request.Arguments) {
				return nil, nil, validation.New(
					"%s takes %d parameters, %d arguments given",
					request.Method,
					signature.Params().Len(),
					len(request.Arguments),
				)
			}

			return field, signature, nil
		}

		return nil, nil, validation.New(
			"%s has no field %s",
			request.Type,
			request.Field,
		)
	}

	return nil, nil, validation.New(
		"no type %s in %s",
		request.Type,
		request.PackagePath,
	)
}
