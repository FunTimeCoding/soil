package certificate

func (c Certificate) Issued() bool {
	return c.Ready && !c.Issuing
}
