package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tool_call"
)

func (s *Service) recordCalls(
	x context.Context,
	identifier string,
	calls []*tool_call.Call,
) {
	s.recordContextLoads(x, identifier, calls)
	s.recordToolCalls(x, identifier, calls)
}
