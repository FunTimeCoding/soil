package backup_role

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
)

func (r *Role) Restore(
	x context.Context,
	instance string,
	name string,
	target string,
) (string, error) {
	switch target {
	case relationalConstant.RestoreBeside:
		return r.backup.Restore(x, instance, name, "")
	case relationalConstant.RestoreInPlace:
		i, found := r.inventory.Find(instance)

		if !found {
			return "", not_found.New(inventoryConstant.InstanceKind, instance)
		}

		return r.backup.Restore(x, instance, name, i.Database)
	default:
		return "", validation.New(relationalConstant.TargetRefused, target)
	}
}
