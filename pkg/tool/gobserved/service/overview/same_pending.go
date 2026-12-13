package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
	"maps"
)

func samePending(
	a *pending.Pending,
	b *pending.Pending,
) bool {
	return a.Rule == b.Rule && a.Since.Equal(b.Since) &&
		maps.Equal(a.Labels, b.Labels)
}
