package jinja_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func kindName(k constant.NodeKind) string {
	switch k {
	case constant.NodeKindOutput:
		return "output"
	case constant.NodeKindIf:
		return "if"
	case constant.NodeKindFor:
		return "for"
	case constant.NodeKindAssign:
		return "set"
	case constant.NodeKindMacro:
		return "macro"
	case constant.NodeKindInclude:
		return "include"
	case constant.NodeKindImport:
		return "import"
	case constant.NodeKindFromImport:
		return "from"
	case constant.NodeKindExpressionStatement:
		return "do"
	case constant.NodeKindSaltImport:
		return "salt import"
	}

	return "other"
}
