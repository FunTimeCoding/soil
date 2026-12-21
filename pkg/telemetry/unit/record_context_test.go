package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/telemetry"
	"github.com/funtimecoding/soil/pkg/telemetry/constant"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestRecordOfCancelledCallerStillPosts(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{}`))
	host, port := upstream_server.HostPort(t, s.URL)
	c := telemetry.New(host, port, true)
	defer c.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	c.Record(
		x,
		record.NewDomain(
			"alfa_list",
			constant.CommandLine,
			constant.User,
			constant.Success,
		),
	)
	c.Flush()
	assert.Integer(t, 1, s.Count())
}
