package turn_scheduler

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler/session_key"
)

func Session(x context.Context) string {
	result, _ := x.Value(session_key.Key{}).(string)

	return result
}
