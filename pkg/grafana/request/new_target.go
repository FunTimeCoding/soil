package request

func NewTarget(
	expression string,
	reference string,
) *Target {
	return &Target{Expression: expression, Reference: reference}
}
