package target_match

import "github.com/funtimecoding/soil/pkg/salt/constant"

func booleanTruth(b bool) constant.Truth {
	if b {
		return constant.TruthTrue
	}

	return constant.TruthFalse
}
