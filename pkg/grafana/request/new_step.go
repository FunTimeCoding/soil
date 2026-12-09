package request

func NewStep(
	color string,
	value *float64,
) *Step {
	return &Step{Color: color, Value: value}
}
