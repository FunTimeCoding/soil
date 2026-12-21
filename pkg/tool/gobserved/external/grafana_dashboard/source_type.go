package grafana_dashboard

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
)

func sourceType(kind string) string {
	if kind == constant.LogsKind {
		return grafanaConstant.LokiType
	}

	return grafanaConstant.PrometheusType
}
