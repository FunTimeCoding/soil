package certificate_check

func (c *Check) Verified() bool {
	return c.PublicVerified || c.InternalVerified
}
