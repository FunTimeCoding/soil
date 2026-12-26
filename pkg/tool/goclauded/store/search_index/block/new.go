package block

func New(
	identifier string,
	role string,
	kind string,
	turnTime string,
	text string,
) *Block {
	return &Block{
		Identifier: identifier,
		Role:       role,
		Kind:       kind,
		TurnTime:   turnTime,
		Text:       text,
	}
}
