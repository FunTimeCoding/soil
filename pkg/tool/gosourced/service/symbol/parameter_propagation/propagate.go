package parameter_propagation

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func (p *Propagation) Propagate(
	t *addition.Target,
	owner *packages.Package,
	file *ast.File,
	path []ast.Node,
	call *ast.CallExpr,
	caller *ast.FuncDecl,
) string {
	reject := func(
		format string,
		arguments ...any,
	) string {
		concern_line.Add(
			p.results,
			p.set,
			call.Pos(),
			constant.ConcernValidation,
			false,
			"%s: %s",
			t.Function.Name(),
			fmt.Sprintf(format, arguments...),
		)

		return ""
	}
	name, count := callerParameter(owner, path, t.Type)

	switch {
	case count > 1:
		return reject(
			"the caller has %d parameters of type %s",
			count,
			t.Addition.Type,
		)
	case count == 1 && (name == "" || name == "_"):
		return reject(
			"the caller's %s parameter is blank; name it with name_parameters",
			t.Addition.Type,
		)
	case count == 1 && !types.Identical(
		visibleType(owner, call.Pos(), name),
		t.Type,
	):

		return reject("the caller's %s is shadowed at the call", name)
	case count == 1:
		return name
	}

	if caller == nil {
		return reject(
			"called outside a function, where %s cannot be added",
			t.Addition.Parameter,
		)
	}

	if p.queued[caller] {
		return t.Addition.Parameter
	}

	if reason := p.fixedSignature(owner, file, caller); reason != "" {
		return reject(
			"%s cannot gain %s: %s",
			caller.Name.Name,
			t.Addition.Parameter,
			reason,
		)
	}

	p.queued[caller] = true
	receiver := ""

	if n := named_type.Owner(
		owner.TypesInfo.Defs[caller.Name].(*types.Func),
	); n != nil {
		receiver = n.Obj().Name()
	}

	p.pending = append(
		p.pending,
		addition.NewParameter(
			owner.PkgPath,
			caller.Name.Name,
			receiver,
			t.Addition.Parameter,
			t.Addition.Type,
			0,
			t.Addition.Argument,
		).WithAlternatives(t.Addition.Alternatives...),
	)
	concern_line.Add(
		p.results,
		p.set,
		call.Pos(),
		constant.ConcernPropagated,
		true,
		"%s gains %s: no argument fits its call to %s",
		caller.Name.Name,
		t.Addition.Parameter,
		t.Function.Name(),
	)

	return t.Addition.Parameter
}
