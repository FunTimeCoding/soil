package change_sink

import (
	"github.com/funtimecoding/soil/pkg/lint/types/symbol_move"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/sink_operation"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
)

type Sink struct {
	root    string
	layer   *layer.Layer
	changes int
	renames []*sink_operation.Operation
	symbols []*symbol_move.Move
	dropped []string
}
