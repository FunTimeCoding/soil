package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"io"
	"net"
	"testing"
)

func TestUnfinishedRequestHeaderDropped(t *testing.T) {
	p, n := system.ClaimPort()
	l := lifecycle.New(logger.New(t.Context())).WithServer(
		server.New(
			identity.Example(),
			option.New(""),
			memory.New(),
			func(*guard.Mux) {},
		).WithListener(n).WithHeaderTimeout(constant.FixtureStreamLimit),
	)
	l.Run(t.Context())
	defer l.Close()
	c, e := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", p))
	assert.NoError(t, e)
	defer errors.PanicClose(c)
	_, f := fmt.Fprint(c, "GET /health HTTP/1.1\r\nHost: alfa\r\n")
	assert.NoError(t, f)
	dropped := make(chan error, 1)
	go func() {
		_, g := io.ReadAll(c)
		dropped <- g
	}()
	assert.NoError(t, assert.Signalled(t, dropped))
}
