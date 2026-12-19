package tracker_state

import "time"

func New(
	identifier string,
	payload string,
	updateTime time.Time,
) *Record {
	return &Record{
		Identifier: identifier,
		Payload:    payload,
		UpdateTime: updateTime,
	}
}
