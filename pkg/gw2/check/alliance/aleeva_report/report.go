package aleeva_report

type Report struct {
	DiscordName             string            `json:"discordName"`
	DiscordTag              string            `json:"discordTag"`
	DiscordIdentifier       string            `json:"discordId"`
	DiscordJoinTime         string            `json:"discordJoinTime"`
	DiscordCreationTime     string            `json:"discordCreationTime"`
	Permissions             []string          `json:"permissions"`
	Gw2Accounts             []string          `json:"gw2Accounts"`
	ValidKeys               map[string]bool   `json:"validKeys"`
	ServerGuildMembership   any               `json:"inServerGuild"`
	FollowerGuildMembership map[string]bool   `json:"inFollowerGuild"`
	WvwTeams                map[string]string `json:"wvwTeams"`
	WvwGuilds               map[string]string `json:"wvwGuilds"`
	AccountCreation         map[string]string `json:"accountCreation"`
	LastOnline              map[string]string `json:"lastOnline"`
	IsAdmin                 bool              `json:"isAdmin"`
	IsBoosting              bool              `json:"isBoosting"`
	IsTimedOut              bool              `json:"isTimedOut"`
	IsPending               bool              `json:"isPending"`
}
