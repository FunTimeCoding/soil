package route_table

import "github.com/funtimecoding/soil/pkg/network/route_entry"

func New(entries ...*route_entry.Entry) *Table {
	return &Table{entries: entries}
}
