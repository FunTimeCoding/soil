package process_entry

import "time"

func New(
	identifier int32,
	parent int32,
	name string,
	start time.Time,
) *Entry {
	return &Entry{
		Identifier: identifier,
		Parent:     parent,
		Name:       name,
		Start:      start,
	}
}
