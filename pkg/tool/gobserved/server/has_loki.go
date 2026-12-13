package server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"

func hasLoki(i *instance.Instance) bool {
	return i.Loki != nil
}
