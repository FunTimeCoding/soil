package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/observer_tester"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
)

func TestPollCollectsResources(t *testing.T) {
	o := observer_tester.New(t)
	o.Populate()
	w := o.Observer()
	w.Poll(t.Context())
	assert.Integer(
		t,
		2,
		testutil.CollectAndCount(o.Registry, "proxmox_guest_status"),
	)
	assert.Integer(
		t,
		1,
		testutil.CollectAndCount(o.Registry, "proxmox_node_status"),
	)
	assert.Integer(
		t,
		1,
		testutil.CollectAndCount(o.Registry, "proxmox_guest_backup_missing"),
	)
	assert.Integer(
		t,
		1,
		testutil.CollectAndCount(o.Registry, "proxmox_node_update_pending"),
	)

	if e := testutil.GatherAndCompare(
		o.Registry,
		strings.NewReader(observer_tester.ScrapeSuccess("1")),
		"proxmox_scrape_success",
	); e != nil {
		t.Errorf("%v", e)
	}
}

func TestPollFailureClearsResources(t *testing.T) {
	o := observer_tester.New(t)
	o.Populate()
	w := o.Observer()
	w.Poll(t.Context())
	o.Alfa().Hypervisor.SetFailure(errors.New("hypervisor unreachable"))
	w.Poll(t.Context())
	assert.Integer(
		t,
		0,
		testutil.CollectAndCount(o.Registry, "proxmox_guest_status"),
	)
	assert.Integer(
		t,
		0,
		testutil.CollectAndCount(o.Registry, "proxmox_node_status"),
	)

	if e := testutil.GatherAndCompare(
		o.Registry,
		strings.NewReader(observer_tester.ScrapeSuccess("0")),
		"proxmox_scrape_success",
	); e != nil {
		t.Errorf("%v", e)
	}
}
