package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/observer_tester"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
)

func TestPollGuestLabelSet(t *testing.T) {
	o := observer_tester.New(t)
	o.Populate()
	w := o.Observer()
	w.Poll(t.Context())

	if e := testutil.GatherAndCompare(
		o.Registry,
		strings.NewReader(observer_tester.GuestStatusExposition()),
		"proxmox_guest_status",
	); e != nil {
		t.Errorf("%v", e)
	}
}
