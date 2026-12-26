package observability_instance

import (
	"fmt"
	"maps"
	"slices"
)

func CheckReads(v *Inventory) error {
	prometheus := map[string]bool{}

	for _, i := range v.Instances {
		prometheus[i.Name] = i.Prometheus != nil
	}

	for _, i := range v.Instances {
		if i.Grafana == nil {
			continue
		}

		for _, uid := range slices.Sorted(maps.Keys(i.Grafana.Reads)) {
			target := i.Grafana.Reads[uid]

			if !prometheus[target] {
				return fmt.Errorf(
					"instance %s binds datasource %s to %s, which has no prometheus",
					i.Name,
					uid,
					target,
				)
			}
		}
	}

	return nil
}
