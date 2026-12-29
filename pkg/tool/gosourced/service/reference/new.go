package reference

import (
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace"
)

func New(
	i *inventory.Inventory,
	w *workspace.Service,
	c *commit.Service,
) *Service {
	return &Service{inventory: i, workspace: w, commit: c}
}
