package actor

func New(
	kind string,
	identifier string,
) *Actor {
	return &Actor{Kind: kind, Identifier: identifier}
}
