package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func iterableTruth(v *value.Value) constant.Truth {
	switch v.Kind {
	case constant.ValueKindFailed, constant.ValueKindUndefined:
		return constant.TruthFailed
	case constant.ValueKindList:
		return booleanTruth(len(v.Items) > 0)
	case constant.ValueKindString:
		return booleanTruth(v.Text != "")
	case constant.ValueKindDictionary:
		if v.Partial {
			return constant.TruthUnknown
		}

		return booleanTruth(len(v.Entries) > 0)
	}

	return constant.TruthUnknown
}
