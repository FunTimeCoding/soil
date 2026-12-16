package scan_tester

import "github.com/funtimecoding/soil/pkg/strings/join"

func ComponentSpec(components string) string {
	return join.Empty(
		"---\nopenapi: \"3.0.0\"\ninfo:\n  title: gotestd\n  version: 1.0.0\n",
		"paths:\n  /api/things:\n    get: {}\ncomponents:\n  schemas:\n",
		components,
	)
}
