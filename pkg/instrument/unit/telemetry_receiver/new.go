package telemetry_receiver

import (
	"encoding/json"
	gotelemetrydConstant "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func New(t *testing.T) *Receiver {
	t.Helper()
	result := &Receiver{}
	s := httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				var body client.PostEventJSONRequestBody

				if json.NewDecoder(q.Body).Decode(&body) == nil {
					result.lock.Lock()
					result.outcomes = append(result.outcomes, body.Outcome)
					result.lock.Unlock()
				}

				w.WriteHeader(http.StatusNoContent)
			},
		),
	)
	t.Cleanup(s.Close)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(gotelemetrydConstant.HostEnvironment, host)
	t.Setenv(gotelemetrydConstant.PortEnvironment, strconv.Itoa(port))
	t.Setenv(gotelemetrydConstant.InsecureEnvironment, "1")

	return result
}
