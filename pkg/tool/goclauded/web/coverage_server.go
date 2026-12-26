package web

import "github.com/funtimecoding/soil/pkg/tool/goclauded/domain/tool_coverage"

func coverageServer(
	servers []*tool_coverage.Server,
	name string,
) *tool_coverage.Server {
	for _, e := range servers {
		if e.Name == name {
			return e
		}
	}

	return nil
}
