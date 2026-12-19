package interface_list

import "github.com/funtimecoding/soil/pkg/netbox/types/network_definition"

func (l List) Deletable(expected []*network_definition.Definition) List {
	var result List

	for _, i := range l {
		var found bool

		for _, inner := range expected {
			if i.Name == inner.Name {
				found = true
			}
		}

		if !found {
			result = append(result, i)
		}
	}

	return result
}
