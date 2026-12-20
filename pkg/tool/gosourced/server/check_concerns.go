package server

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
)

func checkConcerns(entries []*concern.Concern) []server.CheckConcern {
	result := make([]server.CheckConcern, 0, len(entries))

	for _, c := range entries {
		result = append(
			result,
			server.CheckConcern{
				Key:      c.Key,
				Text:     c.Text,
				Path:     c.Path,
				Type:     c.Type,
				Line:     c.Line,
				LineText: c.LineText,
				Fixed:    c.Fixed,
				Planned:  c.Planned,
			},
		)
	}

	return result
}
