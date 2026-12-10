package constant

const (
	RosterMarkPrefix   = "roster-"
	RosterActivityPart = "activity"
	RosterStatePart    = "state"
	RosterTogglesPart  = "toggles"
)

const (
	ToggleField    = "toggle"
	ToggleState    = "state"
	ToggleOn       = "on"
	ToggleOff      = "off"
	CruiseToggle   = "cruise"
	GitWriteToggle = "git-write"
	WebActor       = "web"
)

var AllowToggles = []string{"curl", "ssh", "rm", GitWriteToggle}
