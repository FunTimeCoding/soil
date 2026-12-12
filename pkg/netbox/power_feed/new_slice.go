package power_feed

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.PowerFeed) []*Feed {
	var result []*Feed

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
