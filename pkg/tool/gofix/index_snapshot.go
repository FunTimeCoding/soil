package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func indexSnapshot(
	o *option.Fix,
	w *workspace.Workspace,
) *index.Snapshot {
	if o.Snapshot != nil {
		return o.Snapshot
	}

	return index.New(o.Index, w.Layer().Trees(), o.Root, face.Kind())
}
