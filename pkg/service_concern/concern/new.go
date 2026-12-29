package concern

import "time"

func New(
	kind string,
	subject string,
	reason string,
	startTime time.Time,
	link string,
) *Concern {
	return &Concern{
		Kind:      kind,
		Subject:   subject,
		Reason:    reason,
		StartTime: startTime,
		Link:      link,
	}
}
