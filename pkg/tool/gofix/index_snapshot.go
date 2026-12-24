package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
)

func (r *run) indexSnapshot(o *option.Fix) *index.Snapshot {
	if o.Snapshot != nil {
		return o.Snapshot
	}

	return index.New(
		o.Index,
		r.workspace.Layer().Trees(),
		o.Root,
		index.WithKinds(face.Kind()),
	)
}
