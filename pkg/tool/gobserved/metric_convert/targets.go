package metric_convert

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
)

func Targets(v []*target.Target) []*SlimTarget {
	result := []*SlimTarget{}

	for _, t := range v {
		s := &SlimTarget{Job: t.Job, Namespace: t.Namespace}

		for _, m := range t.Metrics {
			slim := &SlimMetric{Name: m.Name, Type: m.Type, Help: m.Help}

			for _, u := range m.Users {
				slim.Users = append(slim.Users, join.Space(u.Kind, u.Name))
			}

			s.Metrics = append(s.Metrics, slim)
		}

		result = append(result, s)
	}

	return result
}
