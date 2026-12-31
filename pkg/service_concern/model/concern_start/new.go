package concern_start

import "time"

func New(
	kind string,
	source string,
	subject string,
	startTime time.Time,
) *Start {
	return &Start{
		Kind:      kind,
		Source:    source,
		Subject:   subject,
		StartTime: startTime,
	}
}
