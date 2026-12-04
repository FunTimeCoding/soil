package state_tree

import "github.com/funtimecoding/soil/pkg/salt/types/top_entry"

func (t *Tree) idleEntries() ([]*top_entry.Entry, []*top_entry.Entry) {
	idle := []*top_entry.Entry{}
	var active []*top_entry.Entry

	for _, e := range t.entriesWhere(isLive) {
		if t.rendered(e) {
			active = append(active, e)

			continue
		}

		idle = append(idle, e)
	}

	return idle, active
}
