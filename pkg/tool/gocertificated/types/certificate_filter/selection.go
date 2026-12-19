package certificate_filter

import "time"

type Selection struct {
	Authority    *string
	Kind         *string
	ExpiryCutoff *time.Time
	Revoked      *bool
	Limit        *int
}
