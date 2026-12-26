package web

import "github.com/funtimecoding/soil/pkg/tool/goclauded/domain/permission_report"

func permissionRow(
	r *permission_report.Report,
	blocker string,
) *permission_report.Row {
	for _, w := range r.Rows {
		if w.Blocker == blocker {
			return w
		}
	}

	return nil
}
