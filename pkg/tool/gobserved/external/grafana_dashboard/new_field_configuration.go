package grafana_dashboard

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"
)

func newFieldConfiguration(p *panel.Panel) *request.FieldConfiguration {
	result := request.NewDefaults(p.Unit)

	if len(p.Thresholds) > 0 {
		steps := []*request.Step{request.NewStep(constant.BaseColor, nil)}

		for _, c := range p.Thresholds.Colors() {
			steps = append(steps, request.NewStep(c, new(p.Thresholds[c])))
		}

		result.Color = request.NewColor(grafanaConstant.ThresholdColorMode)
		result.Thresholds = request.NewThresholds(
			grafanaConstant.AbsoluteThreshold,
			steps,
		)
	}

	if result.Unit == "" && result.Thresholds == nil {
		return nil
	}

	return request.NewFieldConfiguration(result)
}
