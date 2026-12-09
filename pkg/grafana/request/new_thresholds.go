package request

func NewThresholds(
	mode string,
	steps []*Step,
) *Thresholds {
	return &Thresholds{Mode: mode, Steps: steps}
}
