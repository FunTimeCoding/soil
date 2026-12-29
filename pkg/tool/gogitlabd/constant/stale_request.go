package constant

import "time"

const (
	StaleRequest = "stale_request"

	StaleAge      = 7 * 24 * time.Hour
	StaleInterval = 5 * time.Minute

	StaleEvent      = "stale"
	StaleTitle      = "Waiting for you"
	StaleUnread     = "not read yet"
	StaleFailFormat = "%s: %s"
	StaleCardFormat = "stale-%s-%d-%d"
	StaleAgeFormat  = "%d days"
	StaleLinkLabel  = "Open in GitLab"
	RequestMark     = "!%d"
)
