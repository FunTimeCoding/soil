package name_constraint

func (c *Constraint) Closed() *Constraint {
	result := New()
	result.PermittedDomain = c.PermittedDomain
	result.PermittedAddress = c.PermittedAddress

	if len(c.PermittedAddress) == 0 {
		result.ExcludedAddress = everyAddress()
	}

	return result
}
