package measure

import (
	"github.com/funtimecoding/soil/pkg/console/table"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/measure/summary"
)

func addSummary(
	t *table.Table,
	s *summary.Summary,
) {
	t.Add(
		s.Language,
		integers.Format(s.Files),
		integers.Format(s.Count.Blank),
		integers.Format(s.Count.Comment),
		integers.Format(s.Count.Code),
	)
}
