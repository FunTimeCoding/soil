package backup_role

import "context"

func (r *Role) StoreSize(
	x context.Context,
	instance string,
) (int64, error) {
	return r.backup.StoreSize(x, instance)
}
