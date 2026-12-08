package job

import "maps"

import "github.com/funtimecoding/soil/pkg/errors/constant"

func (e *JobError) ErrorContext() (string, map[string]any) {
	result := map[string]any{
		constant.Identifier: e.Identifier,
		constant.Kind:       e.Kind,
	}
	maps.Copy(result, e.Detail)

	return constant.Job, result
}
