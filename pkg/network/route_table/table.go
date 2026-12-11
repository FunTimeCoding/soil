package route_table

import "github.com/funtimecoding/soil/pkg/network/route_entry"

type Table struct {
	entries []*route_entry.Entry
}
