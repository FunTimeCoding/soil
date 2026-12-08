package symbol

import "github.com/funtimecoding/soil/pkg/source/index"

func reachingHolder(
	snapshot *index.Snapshot,
	holders []string,
	target string,
) (string, bool) {
	for _, h := range holders {
		if h == target {
			return h, true
		}

		dependencies, complete := snapshot.Dependencies(h)

		if dependencies[target] || !complete {
			return h, true
		}
	}

	return "", false
}
