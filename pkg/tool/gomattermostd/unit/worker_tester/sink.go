package worker_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/notify_sink"
)

func (o *Tester) Sink() (*notify_sink.Sink, face.Client) {
	o.t.Helper()
	result, connector := o.SinkConnector()
	c := connector()
	o.t.Cleanup(c.Close)

	return result, c
}
