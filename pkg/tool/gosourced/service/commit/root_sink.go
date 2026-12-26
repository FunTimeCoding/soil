package commit

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"

func RootSink(
	outs []*change_sink.Sink,
	root string,
) *change_sink.Sink {
	for _, o := range outs {
		if o.Root() == root {
			return o
		}
	}

	return nil
}
