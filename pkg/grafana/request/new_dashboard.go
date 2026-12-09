package request

func NewDashboard(
	identifier string,
	title string,
	timezone string,
	refresh string,
	schemaVersion int,
) *Dashboard {
	return &Dashboard{
		Identifier:    identifier,
		Title:         title,
		Timezone:      timezone,
		Refresh:       refresh,
		SchemaVersion: schemaVersion,
	}
}
