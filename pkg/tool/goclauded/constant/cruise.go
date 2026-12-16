package constant

import "time"

const (
	CruiseEnabled  = "on"
	CruiseDisabled = "off"
)

const (
	CruiseInterval = 30 * time.Second
	WakeWindow     = time.Hour
	CruiseGrace    = 15 * time.Minute
)

const (
	CruiseTool = "cruise"
	Grace      = "grace"
)

var CruiseKinds = []string{QueueMessage, QueueNotification, QueuePulse}
