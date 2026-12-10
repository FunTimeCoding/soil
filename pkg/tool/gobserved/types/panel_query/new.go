package panel_query

func New(
	title string,
	kind string,
	query string,
) *PanelQuery {
	return &PanelQuery{Title: title, Kind: kind, Query: query}
}
