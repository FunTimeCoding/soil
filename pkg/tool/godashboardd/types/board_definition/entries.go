package board_definition

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout/dashboard_entry"

func (d *Definition) Entries() []*dashboard_entry.Entry {
	var result []*dashboard_entry.Entry

	for _, c := range d.Top {
		for _, s := range c.Sections {
			result = append(result, s.Entries...)
		}
	}

	for _, s := range d.Tail.Sections {
		result = append(result, s.Entries...)
	}

	return result
}
