package result

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"

type ModuleUnloaded struct {
	*references.Unloaded
	Module string
}
