package face

import "time"

type Ticker interface {
	Name() string
	ObserveTicks(observe func(time.Duration))
}
