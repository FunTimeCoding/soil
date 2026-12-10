package listing

import "time"

type Listing struct {
	Identifier    string
	Title         string
	InGit         bool
	InGrafana     bool
	Version       int64
	EditedBy      string
	EditedAt      time.Time
	EditedOutside bool
}
