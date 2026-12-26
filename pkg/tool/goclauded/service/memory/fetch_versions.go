package memory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/timeline_entry"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/version_entry"
	"time"
)

func (s *Service) FetchVersions(
	x context.Context,
	since string,
	limit int,
) []*timeline_entry.Entry {
	if since == "" {
		since = "2000-01-01T00:00:00Z"
	}

	var versions []version_entry.Entry

	if e := s.memoryGuard.Do(
		x,
		func(y context.Context) error {
			var f error
			versions, f = s.memory.GetVersions(y, since, limit)

			return f
		},
	); e != nil {
		return []*timeline_entry.Entry{
			timeline_entry.Unreachable(e, s.clock().UTC().Format(time.RFC3339)),
		}
	}
	var entries []*timeline_entry.Entry

	for _, v := range versions {
		entries = append(
			entries,
			timeline_entry.Version(
				v.Name,
				v.Description,
				v.ChangeType,
				v.Source,
				v.ChangeTime,
			),
		)
	}

	return entries
}
