package nil_assertion

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkCall(
	p *packages.Package,
	results *output.Results,
	call *ast.CallExpr,
) {
	name := assertFunction(p, call)

	if name == "" || len(call.Args) != 2 {
		return
	}

	value := call.Args[1]
	var message string

	switch name {
	case constant.AssertTrue:
		operand, op := nilOperand(value)

		if operand == nil {
			return
		}

		message = fmt.Sprintf(
			constant.NilComparisonFormat,
			types.ExprString(call),
			helper(isErrorValue(p.TypesInfo.TypeOf(operand)), op),
		)
	case constant.AssertNil, constant.AssertNotNil:
		if !isErrorValue(p.TypesInfo.TypeOf(value)) {
			return
		}

		message = fmt.Sprintf(
			constant.ErrorNilFormat,
			types.ExprString(call),
			helper(true, operator(name)),
		)
	case constant.AssertFatalOnError, constant.AssertError:
		v := p.TypesInfo.TypeOf(value)

		if !isConcreteError(v) {
			return
		}

		message = fmt.Sprintf(
			constant.ConcreteErrorFormat,
			types.ExprString(call),
			v,
			helper(false, operator(name)),
		)
	default:
		return
	}

	results.AddConcern(
		concern.NewPosition(
			constant.NilAssertionKey,
			message,
			p.Fset.Position(call.Pos()),
		),
	)
}
