package matcher

func New(
	name string,
	kind string,
	value string,
) *Matcher {
	return &Matcher{Name: name, Type: kind, Value: value}
}
