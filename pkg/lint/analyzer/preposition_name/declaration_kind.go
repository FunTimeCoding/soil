package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/types"
)

func declarationKind(o types.Object) constant.DeclarationKind {
	switch v := o.(type) {
	case *types.Func:
		r := v.Type().(*types.Signature).Recv()

		if r == nil {
			return constant.DeclarationFunction
		}

		if types.IsInterface(r.Type()) {
			return constant.DeclarationInterfaceMethod
		}

		return constant.DeclarationMethod
	case *types.TypeName:
		return constant.DeclarationType
	case *types.Const:
		return constant.DeclarationConstant
	case *types.PkgName:
		return constant.DeclarationImport
	case *types.Label:
		return constant.DeclarationLabel
	case *types.Var:
		switch v.Kind() {
		case types.FieldVar:
			return constant.DeclarationField
		case types.PackageVar:
			return constant.DeclarationVariable
		case types.ParamVar:
			return constant.DeclarationParameter
		case types.ResultVar:
			return constant.DeclarationResult
		case types.RecvVar:
			return constant.DeclarationReceiver
		}
	}

	return constant.DeclarationLocal
}
