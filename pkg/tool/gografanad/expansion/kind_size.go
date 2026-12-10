package expansion

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func KindSize(kind string) (int, int) {
	switch kind {
	case constant.StatKind:
		return constant.StatWidth, constant.StatHeight
	case constant.LogsKind:
		return grafanaConstant.GridWidth, constant.LogsHeight
	case constant.SeriesKind:
		return grafanaConstant.GridWidth, constant.SeriesHeight
	}

	return grafanaConstant.GridWidth, constant.TableHeight
}
