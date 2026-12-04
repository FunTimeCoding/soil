package evaluation

import "github.com/funtimecoding/soil/pkg/salt/constant"

func Conjunction(truths ...constant.Truth) constant.Truth {
	result := constant.TruthTrue

	for _, t := range truths {
		switch t {
		case constant.TruthFalse:
			return constant.TruthFalse
		case constant.TruthUnknown, constant.TruthFailed:
			result = constant.TruthUnknown
		}
	}

	return result
}
