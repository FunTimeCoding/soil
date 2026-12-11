package outage_server

import webConstant "github.com/funtimecoding/soil/pkg/web/constant"

func Elsewhere(operations ...[]string) map[string]webConstant.OutageReach {
	result := map[string]webConstant.OutageReach{}

	for _, group := range operations {
		for _, name := range group {
			result[name] = webConstant.OutageElsewhere
		}
	}

	return result
}
