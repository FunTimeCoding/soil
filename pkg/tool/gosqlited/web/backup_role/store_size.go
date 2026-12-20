package backup_role

import "context"

func (r *Role) StoreSize(
	_ context.Context,
	instance string,
) (int64, error) {
	return r.backup.StoreSize(instance)
}
