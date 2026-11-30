package request

func NewHeader(
	name string,
	value string,
) *Header {
	return &Header{Name: name, Value: NewText(value)}
}
