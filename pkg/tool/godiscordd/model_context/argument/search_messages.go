package argument

type SearchMessages struct {
	GuildIdentifier string `json:"guild_id"`
	Query           string `json:"query"`
	Limit           int    `json:"limit"`
}
