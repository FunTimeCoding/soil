package symbol

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/ast"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func additionTarget(
	all []*packages.Package,
	set *token.FileSet,
	a *addition.Parameter,
	f *types.Func,
	names map[string][]string,
	explicit map[string]string,
	index map[string]*types.Package,
	refuse func(string, ...any),
) *addition.Target {
	owner, file := symbol_locator.FindOwningFile(all, f.Pos())
	var declaration *ast.FuncDecl
	var method *ast.Field
	var signature *ast.FuncType
	var body *ast.BlockStmt
	var at token.Pos

	if isInterfaceMethod(f) {
		method = interfaceMethodField(file, f.Pos())

		if method == nil {
			refuse("%s has no declaration to rewrite", f.FullName())

			return nil
		}

		signature = method.Type.(*ast.FuncType)
		at = method.Pos()
	} else {
		declaration = functionDeclaration(file, f.Pos())

		if declaration == nil || declaration.Body == nil {
			refuse("%s has no body to rewrite", f.FullName())

			return nil
		}

		signature = declaration.Type
		body = declaration.Body
		at = declaration.Pos()
	}

	for _, field := range signature.Params.List {
		if len(field.Names) == 0 {
			refuse("%s has unnamed parameters; name them first", f.FullName())

			return nil
		}
	}

	s := f.Type().(*types.Signature)
	count := s.Params().Len()

	if a.Position < 0 || a.Position > count {
		refuse(
			"position %d is out of range for %s, which has %d parameters",
			a.Position,
			f.FullName(),
			count,
		)

		return nil
	}

	if s.Variadic() && a.Position == count {
		refuse(
			"position %d follows the variadic parameter of %s",
			a.Position,
			f.FullName(),
		)

		return nil
	}

	if signatureNames(signature)[a.Parameter] {
		refuse(
			"%s already has a parameter or result named %s",
			f.FullName(),
			a.Parameter,
		)

		return nil
	}

	if body != nil && bodyUsesName(body, a.Parameter) {
		refuse(
			"%s already uses %s in its body; the parameter would collide or shadow",
			f.FullName(),
			a.Parameter,
		)

		return nil
	}

	t, qualifiers, g := evaluate(
		set,
		owner,
		at,
		a.Type,
		true,
		names,
		explicit,
		index,
	)

	if g != nil {
		refuse("%s: %s", f.FullName(), g)

		return nil
	}

	result := addition.NewTarget(a, f, owner, file, declaration, t, qualifiers)
	result.Method = method

	return result
}
