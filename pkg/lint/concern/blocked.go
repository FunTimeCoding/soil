package concern

func (c *Concern) Blocked() bool {
	return !c.Fixed && !c.Planned
}
