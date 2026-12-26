package timeline_entry

import "fmt"

func Version(
	name string,
	description string,
	changeType string,
	source string,
	changeTime string,
) *Entry {
	return &Entry{
		Timestamp: changeTime,
		Kind:      fmt.Sprintf("memory_%s", changeType),
		Actor:     source,
		Metadata: map[string]string{
			"name":        name,
			"description": description,
		},
	}
}
