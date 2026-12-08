package inventory

func (i *Inventory[T, P]) ResolveParameter(instance *string) (string, error) {
	if instance == nil {
		return i.ResolveInstance("")
	}

	return i.ResolveInstance(*instance)
}
