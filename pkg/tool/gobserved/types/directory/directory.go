package directory

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
)

type Directory struct {
	Targets    []*target.Target
	Unresolved []*unresolved.Unresolved
}
