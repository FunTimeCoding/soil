package grafana_dashboard

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"
)

func newPanel(
	identifier int,
	p *panel.Panel,
	position *request.Position,
	source *request.Datasource,
) *request.Panel {
	result := request.NewPanel(
		identifier,
		p.Title(),
		"",
		position,
		source,
		request.NewTarget(p.Query, constant.Reference),
	)

	switch p.Kind() {
	case constant.StatKind:
		result.Type = grafanaConstant.StatPanel
		result.FieldConfiguration = newFieldConfiguration(p)
	case constant.TableKind:
		result.Type = grafanaConstant.TablePanel
		result.Targets[0].Format = grafanaConstant.TableFormat
		result.Targets[0].Instant = true
		result.FieldConfiguration = newFieldConfiguration(p)
		result.Transformations = newColumnTransformations(p)
	case constant.LogsKind:
		result.Type = grafanaConstant.LogsPanel
		result.Options = newLogsOptions()
	case constant.SeriesKind:
		result.Type = grafanaConstant.SeriesPanel
		result.Targets[0].Legend = p.Legend
		result.FieldConfiguration = newFieldConfiguration(p)
	}

	return result
}
