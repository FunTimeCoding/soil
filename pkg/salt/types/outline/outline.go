package outline

import (
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_tag"
)

type Outline struct {
	Entries []*outline_entry.Entry
	Tags    []*outline_tag.Tag
}
