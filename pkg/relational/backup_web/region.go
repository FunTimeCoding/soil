package backup_web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/backup_web/backup_page"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"maragu.dev/gomponents"
)

func (s *Server) region(
	x context.Context,
	open string,
	alert string,
) (gomponents.Node, error) {
	var summaries []*backup_summary.Summary

	for _, i := range s.backups.Instances() {
		v, e := s.summary(x, i)

		if e != nil {
			return nil, e
		}

		summaries = append(summaries, v)
	}

	return backup_page.Region(
		summaries,
		open,
		s.backups.RestoreTargets(),
		alert,
	), nil
}
