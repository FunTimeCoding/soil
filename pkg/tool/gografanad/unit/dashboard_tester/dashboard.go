package dashboard_tester

import "github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"

func (o *Tester) Dashboard(identifier string) *dashboard.Dashboard {
	o.t.Helper()

	for _, d := range o.dashboards {
		if d.Identifier == identifier {
			return d
		}
	}

	o.t.Fatalf("no dashboard in fixture: %s", identifier)

	return nil
}
