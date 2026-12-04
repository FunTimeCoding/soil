package value

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"slices"
)

func (v *Value) Lookup(key string) *Value {
	if entry, found := v.Entries[key]; found {
		return entry
	}

	if v.Partial && !slices.Contains(v.Collected, key) {
		return NewKind(constant.ValueKindUnknown)
	}

	return NewKind(constant.ValueKindUndefined)
}
