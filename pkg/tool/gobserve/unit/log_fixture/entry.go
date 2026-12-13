package log_fixture

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

func Entry(
	at string,
	namespace string,
	line string,
) client.LogEntry {
	return client.LogEntry{
		Time:   at,
		Labels: map[string]string{"namespace": namespace, "stream": "stdout"},
		Line:   &line,
	}
}
