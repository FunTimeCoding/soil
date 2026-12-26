package hit

func New(
	identifier string,
	role string,
	kind string,
	turnTime string,
	snippet string,
) *Hit {
	return &Hit{
		Identifier: identifier,
		Role:       role,
		Kind:       kind,
		TurnTime:   turnTime,
		Snippet:    snippet,
	}
}
