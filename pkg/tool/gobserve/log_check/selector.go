package log_check

import "fmt"

func selector(
	container string,
	namespace string,
) string {
	if namespace == "" {
		return fmt.Sprintf("{container=%q}", container)
	}

	return fmt.Sprintf("{container=%q, namespace=%q}", container, namespace)
}
