package face

import "time"

type PeerCalls interface {
	ObserveCalls(observe func(time.Duration))
}
