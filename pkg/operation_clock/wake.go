package operation_clock

func (c *Clock) Wake() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}
