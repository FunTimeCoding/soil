package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/claim"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/claim/message"
	"github.com/funtimecoding/soil/pkg/bubbletea/unit/monitor_tester"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/client"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
	"time"
)

func TestWindowReceivesClaimsThroughSupervisor(t *testing.T) {
	s := base.New(t)
	g := monitor_tester.New(t).ClaimMessage(
		s.Served().Port,
		generativeConstant.ModelContextTestToken,
		memory.New(),
	)
	assert.FatalOnError(t, g.Error)
}

func TestClosingWindowReleasesNoticeNobodyReads(t *testing.T) {
	s := base.New(t)
	m := client.New(
		locator.New(webConstant.Localhost).Port(s.Served().Port).Insecure(),
		bearer.New("bogus"),
	)
	defer m.Close()
	updates := make(chan message.Message, 1)
	updates <- message.Message{}
	c := claim.New(m, updates)
	h := connection_supervisor.New(
		"gomonitord",
		c,
		logger.New(t.Context()),
		memory.New(),
	).WithReport(c.Crossed, c.Refused)
	h.Start(t.Context())
	closed := make(chan struct{})
	go func() {
		h.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("close waited on a notice nobody reads")
	}
}

func TestWindowShowsRefusedClaimStream(t *testing.T) {
	s := base.New(t)
	r := memory.New()
	g := monitor_tester.New(t).ClaimMessage(s.Served().Port, "bogus", r)
	assert.StringContains(t, "stream status: 401", g.Error.Error())
	assert.Count(t, 0, r.Events())
}
