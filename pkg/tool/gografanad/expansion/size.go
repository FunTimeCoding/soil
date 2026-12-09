package expansion

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func size(kind string) (int, int) {
	switch kind {
	case constant.StatKind:
		return constant.StatWidth, constant.StatHeight
	case constant.LogsKind:
		return grafanaConstant.GridWidth, constant.LogsHeight
	}

	return grafanaConstant.GridWidth, constant.TableHeight
}
