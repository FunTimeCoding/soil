package concern_card

func New(
	service string,
	kind string,
) *Card {
	return &Card{Service: service, Kind: kind}
}
