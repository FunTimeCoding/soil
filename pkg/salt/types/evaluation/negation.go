package evaluation

import "github.com/funtimecoding/soil/pkg/salt/constant"

func Negation(t constant.Truth) constant.Truth {
	switch t {
	case constant.TruthTrue:
		return constant.TruthFalse
	case constant.TruthFalse:
		return constant.TruthTrue
	}

	return constant.TruthUnknown
}
