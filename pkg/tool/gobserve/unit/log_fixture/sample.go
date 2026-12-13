package log_fixture

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

func Sample(
	container string,
	namespace string,
	value string,
) client.LogSample {
	return client.LogSample{
		Labels: map[string]string{
			"container": container,
			"namespace": namespace,
		},
		Value: value,
	}
}
