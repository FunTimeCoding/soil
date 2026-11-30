package argument

type SearchUsers struct {
	GuildIdentifier string `json:"guild_id"`
	Query           string `json:"query"`
	Limit           int    `json:"limit"`
}
