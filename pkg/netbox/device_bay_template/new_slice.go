package device_bay_template

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.DeviceBayTemplate) []*Template {
	var result []*Template

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
