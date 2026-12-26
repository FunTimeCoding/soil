package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"net/http"
)

type Server struct {
	dashboards    *dashboard_set.Set
	metric        *metric.Service
	alert         *alert.Service
	log           *log.Service
	overview      *overview.Service
	history       *reader.Reader
	inventory     *observability_instance.Inventory
	reporter      face.Reporter
	interfaceTree http.Handler
}
