package constant

import "time"

const (
	DelayedMergeEnvironment = "DELAYED_MERGE_LABEL"

	DelayedMergeAge      = 3 * 24 * time.Hour
	DelayedMergeInterval = 10 * time.Minute

	DelayedMergeDone    = "delayed_merge"
	DelayedMergeRefused = "delayed_merge_refused"

	LogRequest = "request"
	LogTitle   = "title"
	LogError   = "error"
)
