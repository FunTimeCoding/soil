package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/power_task"
)

func PowerTaskResult(t *power_task.Task) server.PowerTaskResult {
	result := server.PowerTaskResult{TaskId: t.Identifier}

	if t.Recorded != "" {
		result.RecordedStatus = &t.Recorded
	}

	if t.RecordFailure != "" {
		result.RecordFailure = &t.RecordFailure
	}

	return result
}
