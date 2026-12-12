package choice_set

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.CustomFieldChoiceSet) []*Set {
	var result []*Set

	for i := range v {
		result = append(result, New(&v[i]))
	}

	return result
}
