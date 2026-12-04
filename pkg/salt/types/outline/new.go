package outline

import (
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_tag"
)

func New(
	entries []*outline_entry.Entry,
	tags []*outline_tag.Tag,
) *Outline {
	return &Outline{Entries: entries, Tags: tags}
}
