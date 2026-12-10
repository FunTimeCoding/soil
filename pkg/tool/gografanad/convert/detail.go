package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/pair"
)

func Detail(v *pair.Pair) server.DashboardDetail {
	result := server.DashboardDetail{Identifier: v.Identifier}

	if v.Git != nil {
		result.Git = new(GitDashboard(v.Git))
	}

	if v.Grafana != nil {
		result.Grafana = &v.Grafana
	}

	return result
}
