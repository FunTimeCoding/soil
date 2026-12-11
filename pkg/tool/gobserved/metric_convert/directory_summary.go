package metric_convert

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"

func DirectorySummary(v *directory.Directory) *SlimDirectory {
	result := &SlimDirectory{Targets: TargetSummaries(v.Targets)}

	for _, u := range v.Unresolved {
		result.Unresolved = append(
			result.Unresolved,
			&SlimUnresolved{
				Instance:  u.Instance,
				Dashboard: u.Dashboard,
				Panel:     u.Panel,
				Reason:    u.Reason,
			},
		)
	}

	return result
}
