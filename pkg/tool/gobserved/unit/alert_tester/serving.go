package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/prometheus_connection"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net"
	"net/http"
	"net/http/httptest"
)

func (o *Tester) Serving(payload string) *alert.Service {
	o.t.Helper()
	s := httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.Header().Set(webConstant.ContentType, webConstant.Object)
				_, e := w.Write([]byte(payload))
				errors.PanicOnError(e)
			},
		),
	)
	o.t.Cleanup(s.Close)
	i := instance.New("alfa")
	i.Alertmanager = connection.New("127.0.0.1")
	i.Alertmanager.Port = s.Listener.Addr().(*net.TCPAddr).Port
	i.Prometheus = prometheus_connection.New("127.0.0.1")

	return pooled(
		o.t,
		inventory.New[instance.Instance](*i),
		func(i *instance.Instance) face.AlertmanagerClient {
			return alertmanager.New(
				i.Alertmanager.Host,
				i.Alertmanager.Port,
				false,
				"",
				"",
			)
		},
		func(*instance.Instance) face.PrometheusClient {
			return mock_client.New(o.t)
		},
		memory.New(),
	)
}
