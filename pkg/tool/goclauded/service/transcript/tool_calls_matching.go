package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tool_call"
	"time"
)

func (s *Service) ToolCallsMatching(
	x context.Context,
	tool string,
	since time.Time,
) ([]*tool_call.Call, error) {
	return s.store.ToolCalls(x, tool, since)
}
