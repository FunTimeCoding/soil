package model_context

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/power_task"

func powerTaskAnswer(t *power_task.Task) map[string]string {
	result := map[string]string{"task_id": t.Identifier}

	if t.Recorded != "" {
		result["recorded_status"] = t.Recorded
	}

	if t.RecordFailure != "" {
		result["record_failure"] = t.RecordFailure
	}

	return result
}
