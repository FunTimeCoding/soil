package preposition_name

import "github.com/funtimecoding/soil/pkg/lint/constant"

func firstPreposition(
	parts []string,
	start int,
) string {
	for _, s := range parts[start:] {
		if constant.Preposition[s] {
			return s
		}
	}

	return ""
}
