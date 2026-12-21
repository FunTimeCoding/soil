package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/observer_tester"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
)

func TestRefusedHypervisorIsLeftToGuard(t *testing.T) {
	o := observer_tester.New(t)
	o.Populate()
	w := o.Observer()
	w.Poll(t.Context())
	o.Alfa().Hypervisor.SetFailure(
		connection.New(
			errorsConstant.Unreachable,
			"alfa",
			"",
			errorsConstant.Refused,
		),
	)
	w.Poll(t.Context())
	o.Alfa().Hypervisor.SetFailure(nil)
	w.Poll(t.Context())
	assert.Count(t, 0, o.Reporter.Events())

	if e := testutil.GatherAndCompare(
		o.Registry,
		strings.NewReader(observer_tester.ScrapeSuccess("0")),
		"proxmox_scrape_success",
	); e != nil {
		t.Errorf("%v", e)
	}
}

func TestPollFailingOtherwiseIsCaptured(t *testing.T) {
	o := observer_tester.New(t)
	o.Populate()
	w := o.Observer()
	w.Poll(t.Context())
	o.Alfa().Hypervisor.SetFailure(errors.New("token rejected"))
	w.Poll(t.Context())
	assert.Count(t, 1, o.Reporter.Events())
}
