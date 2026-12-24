package transcript

import (
	"context"
	claudeToolCall "github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tool_call"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tool_call"
)

func (s *Service) recordToolCalls(
	x context.Context,
	identifier string,
	calls []*claudeToolCall.Call,
) {
	var rows []*tool_call.Call

	for _, c := range calls {
		if !recorded(c.Name) {
			continue
		}

		rows = append(
			rows,
			tool_call.New(
				identifier,
				c.Identifier,
				c.Name,
				c.Input,
				c.Failed,
				parseTimestamp(c.Timestamp),
			),
		)
	}

	if e := s.store.SaveToolCalls(x, rows); e != nil {
		s.reporter.CaptureException(e)
	}
}
