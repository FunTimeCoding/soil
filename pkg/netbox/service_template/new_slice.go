package service_template

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.ServiceTemplate) []*Template {
	var result []*Template

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
