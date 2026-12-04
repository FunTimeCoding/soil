package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (v *Value) Truth() constant.Truth {
	switch v.Kind {
	case constant.ValueKindUndefined, constant.ValueKindFailed:
		return constant.TruthFailed
	case constant.ValueKindUnknown:
		return constant.TruthUnknown
	case constant.ValueKindString:
		return booleanTruth(v.Text != "")
	case constant.ValueKindNumber:
		return booleanTruth(v.Number != 0)
	case constant.ValueKindBoolean:
		return booleanTruth(v.Boolean)
	case constant.ValueKindList:
		return booleanTruth(len(v.Items) > 0)
	case constant.ValueKindDictionary:
		return booleanTruth(len(v.Entries) > 0)
	}

	return constant.TruthFalse
}
