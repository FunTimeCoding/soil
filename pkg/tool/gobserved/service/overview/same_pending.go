package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
	"maps"
)

func samePending(
	a *pending.Pending,
	b *pending.Pending,
) bool {
	return a.Rule == b.Rule && a.StartTime.Equal(b.StartTime) &&
		maps.Equal(a.Labels, b.Labels)
}
