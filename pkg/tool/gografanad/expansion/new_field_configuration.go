package expansion

import (
	"cmp"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/panel"
	"maps"
	"slices"
)

func newFieldConfiguration(p *panel.Panel) *request.FieldConfiguration {
	result := request.NewDefaults(p.Unit)

	if len(p.Thresholds) > 0 {
		steps := []*request.Step{request.NewStep(constant.BaseColor, nil)}
		colors := slices.SortedFunc(
			maps.Keys(p.Thresholds),
			func(a string, b string) int {
				return cmp.Compare(p.Thresholds[a], p.Thresholds[b])
			},
		)

		for _, c := range colors {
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
