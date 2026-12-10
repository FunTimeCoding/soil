package unit

import (
	"bufio"
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
	"time"
)

func TestLiveDashboardHearsWrite(t *testing.T) {
	s := base.New(t)
	x, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r, f := s.ContextServer.UnsignedRequester(t).Exchange(
		s.ContextServer.Target(webConstant.LivePath).
			WithParameter(webConstant.ParameterSubscribe, constant.EventRecent).
			WithContext(x),
	)
	assert.FatalOnError(t, f)
	defer errors.PanicClose(r.Body)
	stream := bufio.NewReader(r.Body)
	s.AwaitLine(stream, join.Empty("event: ", constant.EventRecent))
	_, g := s.MaintenanceClient().PostEntry(
		x,
		client.PostEntryRequest{Action: "restart", Actor: "zulu"},
	)
	assert.FatalOnError(t, g)
	s.AwaitLine(stream, "zulu")
}
