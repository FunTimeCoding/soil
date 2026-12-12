package place

func New(
	kind string,
	identifier int64,
	name string,
) *Place {
	return &Place{Kind: kind, Identifier: identifier, Name: name}
}
