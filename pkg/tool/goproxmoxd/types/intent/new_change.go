package intent

func NewChange(
	name string,
	node string,
	from string,
	to string,
) *Change {
	return &Change{Name: name, Node: node, Old: from, New: to}
}
