package outage_server

import webConstant "github.com/funtimecoding/soil/pkg/web/constant"

func Reaching(tools ...[]string) map[string]webConstant.OutageReach {
	result := map[string]webConstant.OutageReach{}

	for _, group := range tools {
		for _, name := range group {
			result[name] = webConstant.OutageReaches
		}
	}

	return result
}
