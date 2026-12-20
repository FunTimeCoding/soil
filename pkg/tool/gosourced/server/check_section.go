package server

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
)

func checkSection(r *output.Results) server.CheckSection {
	unchecked := make([]server.CheckUnchecked, 0, len(r.Unchecked))

	for _, u := range r.Unchecked {
		unchecked = append(
			unchecked,
			server.CheckUnchecked{
				Path:   u.Path,
				Line:   u.Line,
				Span:   u.Span,
				Reason: string(u.Reason),
			},
		)
	}

	return server.CheckSection{
		Header:    r.Header,
		Entries:   checkConcerns(r.Entries),
		Unchecked: unchecked,
	}
}
