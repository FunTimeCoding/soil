package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
)

func GitDashboard(v *dashboard.Dashboard) server.GitDashboard {
	result := server.GitDashboard{
		Title:  v.Title,
		Home:   v.Home,
		Panels: []server.GitPanel{},
	}

	for _, p := range v.Panels {
		result.Panels = append(result.Panels, GitPanel(p))
	}

	return result
}
