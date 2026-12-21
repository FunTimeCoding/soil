package grafana_dashboard

import (
	"fmt"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/thresholds"
)

func panelThresholds(
	title string,
	d *request.Defaults,
) (thresholds.Thresholds, []string) {
	if d.Color == nil || d.Color.Mode != grafanaConstant.ThresholdColorMode ||
		d.Thresholds == nil || len(d.Thresholds.Steps) == 0 {
		return nil, nil
	}

	var dropped []string

	if base := d.Thresholds.Steps[0].Color; base != constant.BaseColor {
		dropped = append(
			dropped,
			fmt.Sprintf("%s: base color %s, written as green", title, base),
		)
	}

	result := thresholds.Thresholds{}

	for _, s := range d.Thresholds.Steps[1:] {
		if s.Value == nil {
			continue
		}

		if _, taken := result[s.Color]; taken {
			dropped = append(
				dropped,
				fmt.Sprintf(
					"%s: color %s used twice, last step kept",
					title,
					s.Color,
				),
			)
		}

		result[s.Color] = *s.Value
	}

	if len(result) == 0 {
		return nil, dropped
	}

	return result, dropped
}
