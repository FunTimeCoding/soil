package server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"

func instanceName(v *server.Instance) string {
	if v == nil {
		return ""
	}

	return *v
}
