package edge

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
)

type Edge struct {
	Kind      constant.EdgeKind
	Owner     string
	Target    string
	Module    string
	Requisite string
	Incoming  bool
	Modules   []string
	Names     []string
	Guards    []*guard.Guard
	Line      int
}
