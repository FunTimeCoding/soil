package face

import "time"

type Suspension interface {
	Suspended() bool
	Resumed() time.Time
}
