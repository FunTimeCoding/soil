package mock_client

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"

func powerTask(
	r *client.TaskResult,
	e error,
) (*client.PowerTaskResult, error) {
	if e != nil {
		return nil, e
	}

	return &client.PowerTaskResult{TaskId: r.TaskId}, nil
}
