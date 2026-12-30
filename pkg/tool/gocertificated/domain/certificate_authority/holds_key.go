package certificate_authority

func (a *Authority) HoldsKey() bool {
	return a.material.Key != nil
}
