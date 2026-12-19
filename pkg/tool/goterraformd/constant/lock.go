package constant

import "time"

const (
	LockObserveInterval = 30 * time.Second

	LockedMetric   = "terraform_state_locked"
	LockedHelp     = "Whether the terraform state lock is currently held."
	LockAgeMetric  = "terraform_state_lock_age_seconds"
	LockAgeHelp    = "How long the terraform state lock has been held."
	ObservedMetric = "terraform_state_lock_observed_timestamp_seconds"
	ObservedHelp   = "When the terraform state lock was last read successfully."
)
