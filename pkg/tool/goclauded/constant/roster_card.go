package constant

const (
	RosterMarkPrefix   = "roster-"
	RosterActivityPart = "activity"
	RosterStatePart    = "state"
	RosterTogglesPart  = "toggles"
)

const (
	ToggleField     = "toggle"
	ToggleState     = "state"
	ToggleChecked   = "on"
	ToggleUnchecked = "off"
	CruiseToggle    = "cruise"
	GitWriteToggle  = "git-write"
	WebActor        = "web"
)

var AllowToggles = []string{"curl", "ssh", "rm", GitWriteToggle}
