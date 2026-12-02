package ansible_inventory

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func selected(
	fields map[string]any,
	field string,
) []string {
	var result []string

	switch v := fields[field].(type) {
	case []string:
		result = v
	case []any:
		for _, e := range v {
			switch c := e.(type) {
			case string:
				result = append(result, c)
			case map[string]any:
				if s, okay := c[constant.SelectionValue].(string); okay {
					result = append(result, s)
				}
			}
		}
	}

	return result
}
