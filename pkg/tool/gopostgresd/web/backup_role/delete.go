package backup_role

func (r *Role) Delete(
	instance string,
	name string,
) error {
	return r.backup.Delete(instance, name)
}
