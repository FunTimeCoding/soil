package operation_clock

func (c *Clock) drain() {
	select {
	case <-c.wake:
	default:
	}

	select {
	case <-c.wakeSignal:
	default:
	}
}
