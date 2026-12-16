package listing

import "time"

type Listing struct {
	Identifier    string
	Title         string
	InGit         bool
	InGrafana     bool
	Version       int64
	Editor        string
	EditedAt      time.Time
	EditedOutside bool
}
