package service

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Service) []*Service {
	var result []*Service

	for i := range v {
		result = append(result, New(&v[i]))
	}

	return result
}
