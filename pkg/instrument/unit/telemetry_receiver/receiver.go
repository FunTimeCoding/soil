package telemetry_receiver

import "sync"

type Receiver struct {
	lock     sync.Mutex
	outcomes []string
}
