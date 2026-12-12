package tag

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func Names(v []netbox.NestedTag) []string {
	var result []string

	for _, n := range v {
		result = append(result, n.Name)
	}

	return result
}
