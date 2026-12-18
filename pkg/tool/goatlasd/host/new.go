package host

func New(
	kind string,
	identifier int64,
	name string,
) *Host {
	return &Host{Kind: kind, Identifier: identifier, Name: name}
}
