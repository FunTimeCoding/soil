package jinja_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func edgeKindName(k constant.EdgeKind) string {
	switch k {
	case constant.EdgeKindState:
		return "state"
	case constant.EdgeKindInclude:
		return "include"
	case constant.EdgeKindRequisite:
		return "requisite"
	case constant.EdgeKindFile:
		return "file"
	case constant.EdgeKindTemplate:
		return "template"
	}

	return "other"
}
