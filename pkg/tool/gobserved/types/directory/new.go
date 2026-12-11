package directory

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
)

func New(
	targets []*target.Target,
	u []*unresolved.Unresolved,
) *Directory {
	return &Directory{Targets: targets, Unresolved: u}
}
