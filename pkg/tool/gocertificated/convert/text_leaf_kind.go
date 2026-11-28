package convert

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"

func TextLeafKind(value []string) []server.LeafKind {
	var result []server.LeafKind

	for _, v := range value {
		result = append(result, server.LeafKind(v))
	}

	return result
}
