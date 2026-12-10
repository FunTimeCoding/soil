package export

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func kindOf(panelType string) string {
	switch panelType {
	case grafanaConstant.StatPanel:
		return constant.StatKind
	case grafanaConstant.TablePanel:
		return constant.TableKind
	case grafanaConstant.LogsPanel:
		return constant.LogsKind
	case grafanaConstant.SeriesPanel:
		return constant.SeriesKind
	}

	return ""
}
