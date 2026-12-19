package seal_observer

func gaugeValue(b bool) float64 {
	if b {
		return 1
	}

	return 0
}
