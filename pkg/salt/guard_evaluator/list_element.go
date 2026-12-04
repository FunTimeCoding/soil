package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strconv"
)

func listElement(
	list *value.Value,
	part string,
) *value.Value {
	index, e := strconv.Atoi(part)

	if e != nil {
		for _, item := range list.Items {
			if item.Kind == constant.ValueKindDictionary {
				if found, exists := item.Entries[part]; exists {
					return found
				}
			}
		}

		return value.NewKind(constant.ValueKindUndefined)
	}

	return indexLookup(list, index)
}
