package evaluator_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func truthWord(t constant.Truth) string {
	switch t {
	case constant.TruthTrue:
		return "fires"
	case constant.TruthFalse:
		return "never"
	case constant.TruthFailed:
		return "fails"
	}

	return "unknown"
}
