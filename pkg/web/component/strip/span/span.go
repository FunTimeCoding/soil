package span

import "time"

type Span struct {
	Start time.Time
	End   time.Time
	Title string
	Color string
}
