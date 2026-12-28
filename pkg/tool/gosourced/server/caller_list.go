package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func callerList(callers []*result.Caller) []server.Caller {
	entries := make([]server.Caller, 0, len(callers))

	for _, c := range callers {
		entries = append(
			entries,
			server.Caller{
				Kind:     c.Kind,
				Package:  c.Package,
				Function: c.Function,
				Count:    c.Count,
			},
		)
	}

	return entries
}
