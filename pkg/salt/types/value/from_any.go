package value

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"math"
)

func FromAny(v any) *Value {
	switch x := v.(type) {
	case nil:
		return NewKind(constant.ValueKindNone)
	case string:
		return NewString(x)
	case bool:
		return NewBoolean(x)
	case float64:
		return NewNumber(x, x == math.Trunc(x) && math.Abs(x) < 1e15)
	case int:
		return NewNumber(float64(x), true)
	case []any:
		var items []*Value

		for _, item := range x {
			items = append(items, FromAny(item))
		}

		return NewList(items)
	case map[string]any:
		entries := map[string]*Value{}

		for key, item := range x {
			entries[key] = FromAny(item)
		}

		return NewDictionary(entries, false, nil)
	}

	return NewKind(constant.ValueKindUnknown)
}
