package alert_page

import (
	"fmt"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
)

func Summary(o *overview.Overview) []string {
	if !o.Read {
		return nil
	}

	counts := map[string]int{}
	var quiet int

	for _, a := range o.Alerts {
		if a.Suppressed() {
			quiet++

			continue
		}

		counts[a.Severity]++
	}

	var result []string

	for _, s := range prometheusConstant.Severities {
		if counts[s] > 0 {
			result = append(result, fmt.Sprintf("%d %s", counts[s], s))
		}
	}

	if len(result) == 0 {
		result = append(result, "nothing firing")
	}

	if quiet > 0 {
		result = append(result, fmt.Sprintf("%d silenced or inhibited", quiet))
	}

	if len(o.Pending) > 0 {
		result = append(result, fmt.Sprintf("%d pending", len(o.Pending)))
	}

	for _, i := range o.UnreachableInstances {
		result = append(result, fmt.Sprintf("%s unreachable", i))
	}

	for _, i := range o.UnreachableRuleInstances {
		result = append(result, fmt.Sprintf("%s Prometheus unreachable", i))
	}

	return result
}
