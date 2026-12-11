package worker_tester

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
	goclauded "github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/notify_sink"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"net/http"
	"net/http/httptest"
)

func (o *Tester) SinkConnector() (*notify_sink.Sink, func() face.Client) {
	o.t.Helper()
	result := notify_sink.New()
	server := httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				var v client.NotifyRequest
				notation.MustDecode(string(system.ReadAll(q.Body)), &v, false)
				result.Add(v)
				web.EncodeNotation(w, client.DeliveryResponse{})
			},
		),
	)
	o.t.Cleanup(server.Close)

	return result, func() face.Client {
		return goclauded.New(locator.NewOrigin(server.URL), bearer.New(""))
	}
}
