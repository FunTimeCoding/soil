package entry

func New(
	identifier string,
	session string,
	turn string,
	role string,
	kind string,
	turnTime string,
	body string,
) *Entry {
	return &Entry{
		Identifier: identifier,
		Session:    session,
		Turn:       turn,
		Role:       role,
		Kind:       kind,
		TurnTime:   turnTime,
		Body:       body,
	}
}
