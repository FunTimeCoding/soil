package constant

import "time"

type BatchAction string

const (
	BatchDrop BatchAction = "drop"
	BatchHold BatchAction = "hold"
	BatchSend BatchAction = "send"
)

const (
	BatchQuietWindow = 3 * time.Minute
	BatchMaximumHold = 30 * time.Minute
	BatchInterval    = 30 * time.Second

	BatchPulseFormat = "decisions: %d answered - decision_status has them"
)
