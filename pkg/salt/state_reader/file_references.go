package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func (r *Reader) fileReferences(e *outline_entry.Entry) {
	for _, m := range constant.FileReference.FindAllStringSubmatch(e.Content, -1) {
		r.add(constant.EdgeKindFile, r.owner(), m[1], e.Guards, e.Line)
	}
}
