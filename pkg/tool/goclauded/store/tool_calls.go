package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tool_call"
	"time"
)

func (s *Store) ToolCalls(
	x context.Context,
	tool string,
	since time.Time,
) ([]*tool_call.Call, error) {
	var result []*tool_call.Call

	return result, s.database.WithContext(x).Where(
		"instr(tool, ?) > 0 AND call_time >= ?",
		tool,
		since,
	).Order("call_time, identifier").Find(&result).Error
}
