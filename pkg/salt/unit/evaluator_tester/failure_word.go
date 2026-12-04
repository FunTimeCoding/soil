package evaluator_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func failureWord(t constant.Truth) string {
	switch t {
	case constant.TruthTrue:
		return "fails"
	case constant.TruthFalse:
		return "renders"
	}

	return "may fail"
}
