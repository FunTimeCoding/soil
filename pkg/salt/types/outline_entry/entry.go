package outline_entry

import "github.com/funtimecoding/soil/pkg/salt/types/guard"

type Entry struct {
	Content  string
	Indent   int
	Line     int
	Guards   []*guard.Guard
	Children []*Entry
}
