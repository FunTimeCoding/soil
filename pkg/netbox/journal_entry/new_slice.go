package journal_entry

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.JournalEntry) []*Entry {
	var result []*Entry

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
