package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	metric       *metric.Service
	alerts       *alert.Service
	overview     *overview.Service
	history      *reader.Reader
	notifier     face.EventNotifier
	instances    []string
	namedGrafana bool
	reporter     face.Reporter
	view         *view.View
}
