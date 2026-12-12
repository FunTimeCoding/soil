package service

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func parentName(v any) string {
	parent, _ := v.(map[string]any)
	result, _ := parent[constant.NameField].(string)

	return result
}
