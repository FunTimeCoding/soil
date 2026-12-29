package reference

import (
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace"
)

type Service struct {
	inventory *inventory.Inventory
	workspace *workspace.Service
	commit    *commit.Service
}
