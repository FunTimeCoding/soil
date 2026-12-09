package request

func NewPanel(
	identifier int,
	title string,
	kind string,
	position *Position,
	source *Datasource,
	target *Target,
) *Panel {
	return &Panel{
		Identifier: identifier,
		Title:      title,
		Type:       kind,
		Position:   position,
		Datasource: source,
		Targets:    []*Target{target},
	}
}
