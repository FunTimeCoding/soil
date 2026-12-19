package metric_convert

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"

func TargetSummaries(v []*target.Target) []*SlimTargetSummary {
	result := []*SlimTargetSummary{}

	for _, t := range v {
		result = append(
			result,
			&SlimTargetSummary{
				Job:       t.Job,
				Namespace: t.Namespace,
				Own:       t.Own,
				Favourite: t.Favourite,
				Metrics:   len(t.Metrics),
				Used:      t.Used(),
			},
		)
	}

	return result
}
