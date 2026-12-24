package math

func CrossedExcessStep(
	past float64,
	now float64,
	hundredPercent float64,
	percent float64,
) bool {
	if now <= hundredPercent {
		return false
	}

	percentAmount := hundredPercent * percent / 100

	if now < hundredPercent+percentAmount {
		return false
	}

	previousSteps := past / percentAmount
	currentSteps := now / percentAmount

	return int(currentSteps) > int(previousSteps)
}
