package outage_server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/constant"

func RangeStart() map[string]map[string]any {
	return map[string]map[string]any{constant.QueryRange: {"start": "1h"}}
}
