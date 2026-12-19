package fable_snapshot

import "time"

func New(
	percent int,
	reset string,
	resetTime *time.Time,
	createTime time.Time,
) *Snapshot {
	return &Snapshot{
		Percent:    percent,
		Reset:      reset,
		ResetTime:  resetTime,
		CreateTime: createTime,
	}
}
