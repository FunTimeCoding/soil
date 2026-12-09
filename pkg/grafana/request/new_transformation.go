package request

func NewTransformation(
	identifier string,
	options any,
) *Transformation {
	return &Transformation{Identifier: identifier, Options: options}
}
