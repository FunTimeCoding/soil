package dashboard

import (
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/funtimecoding/soil/pkg/grafana/reading"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func (s *Service) reading(
	d *request.Dashboard,
	sources []*datasource.Datasource,
) ([]*usage.Usage, []*unresolved.Unresolved) {
	u := user.New(constant.DashboardUser, d.Title).WithInstance(s.instance)
	var used []*usage.Usage
	var missed []*unresolved.Unresolved

	for _, p := range reading.Panels(d) {
		for _, t := range p.Targets {
			if t.Expression == "" {
				continue
			}

			instance, reason := s.resolve(reading.Source(p, t), sources)

			if reason != "" {
				missed = append(
					missed,
					unresolved.New(s.instance, d.Title, p.Title, reason),
				)

				continue
			}

			if instance != "" {
				used = append(
					used,
					usage.New(instance, u, p.Title, expression(t.Expression)),
				)
			}
		}
	}

	return used, missed
}
