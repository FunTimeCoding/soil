package result

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"

func NewModuleUnloaded(
	module string,
	u *references.Unloaded,
) *ModuleUnloaded {
	return &ModuleUnloaded{Module: module, Unloaded: u}
}
