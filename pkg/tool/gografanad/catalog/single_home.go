package catalog

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"strings"
)

func singleHome(dashboards []*dashboard.Dashboard) error {
	var home []string

	for _, d := range dashboards {
		if d.Home {
			home = append(home, d.Identifier)
		}
	}

	if len(home) > 1 {
		return fmt.Errorf(
			"several home dashboards: %s",
			strings.Join(home, ", "),
		)
	}

	return nil
}
