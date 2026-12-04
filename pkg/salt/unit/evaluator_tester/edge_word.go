package evaluator_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func edgeWord(k constant.EdgeKind) string {
	if k == constant.EdgeKindInclude {
		return "include"
	}

	return "state"
}
