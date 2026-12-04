package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func numericValue(v *value.Value) (float64, bool, bool) {
	switch v.Kind {
	case constant.ValueKindNumber:
		return v.Number, v.Integer, true
	case constant.ValueKindBoolean:
		if v.Boolean {
			return 1, true, true
		}

		return 0, true, true
	}

	return 0, false, false
}
