package expansion

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func sourceType(kind string) string {
	if kind == constant.LogsKind {
		return grafanaConstant.LokiType
	}

	return grafanaConstant.PrometheusType
}
