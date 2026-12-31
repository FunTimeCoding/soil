package exception

func New(
	kind string,
	value string,
) *Exception {
	return &Exception{Type: kind, Value: value}
}
