package backup_role

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
)

func (r *Role) Restore(
	x context.Context,
	instance string,
	name string,
	target string,
) (string, error) {
	if target != relationalConstant.RestoreInPlace {
		return "", validation.New(relationalConstant.TargetRefused, target)
	}

	return r.backup.Restore(x, instance, name)
}
