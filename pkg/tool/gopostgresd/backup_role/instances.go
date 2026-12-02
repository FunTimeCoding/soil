package backup_role

func (r *Role) Instances() []string {
	result := make([]string, 0, len(r.inventory.Instances))

	for _, i := range r.inventory.Instances {
		result = append(result, i.Name)
	}

	return result
}
