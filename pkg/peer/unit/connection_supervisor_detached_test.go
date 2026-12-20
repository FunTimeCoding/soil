package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/absent"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"github.com/funtimecoding/soil/pkg/peer/unit/supervised_peer"
	"os"
	"testing"
	"time"
)

func TestSupervisorCountsAbsentDeviceWithoutReporting(t *testing.T) {
	p := supervised_peer.New()
	p.Refuse(absent.New(os.ErrNotExist), absent.New(os.ErrNotExist))
	r := memory.New()
	h := connection_supervisor.New(
		"tango",
		p,
		logger.New(context.Background()),
		r,
	).WithBackoff(
		time.Millisecond,
		4*time.Millisecond,
	)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	assert.False(t, h.Detached())
	assert.Integer(t, 2, int(h.Outcomes()[errorsConstant.AbsentClass]))
	assert.Integer(t, 1, int(h.Outcomes()[constant.OkayOutcome]))
	assert.Count(t, 0, r.Events())
}
