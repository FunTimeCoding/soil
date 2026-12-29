package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestCreateDeviceSendsNameRoleTypeAndSite(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusCreated),
		upstream_server.WithAnswer(constant.FixtureDevice),
	)
	o := netbox.NewDeviceRoleWithDefaults()
	o.SetId(4)
	y := netbox.NewDeviceTypeWithDefaults()
	y.SetId(5)
	l := netbox.NewSiteWithDefaults()
	l.SetId(6)
	d, e := netbox_tester.New(t, s.URL).CreateDevice(
		t.Context(),
		"bravo",
		device_role.New(o),
		nil,
		device_type.New(y),
		site.New(l),
		nil,
	)
	assert.NoError(t, e)
	assert.Integer(t, 3, int(d.Identifier))
	assert.String(t, http.MethodPost, s.Last().Method)
	assert.String(t, "/api/dcim/devices/", s.Last().URL.Path)
	sent := netbox_tester.SentBody(t, s)
	assert.Any(t, "bravo", sent[constant.NameField])
	assert.Any(t, float64(4), sent["role"])
	assert.Any(t, float64(5), sent["device_type"])
	assert.Any(t, float64(6), sent[constant.SiteField])
	assert.Any(t, "active", sent["status"])
}

func TestCreateDeviceSendsKnownTagsAndTenant(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusOK, http.StatusCreated),
		upstream_server.WithAnswer(
			constant.FixtureTagList,
			constant.FixtureDevice,
		),
	)
	n := netbox.NewTenantWithDefaults()
	n.SetId(13)
	_, e := netbox_tester.New(t, s.URL).CreateDevice(
		t.Context(),
		"bravo",
		device_role.New(netbox.NewDeviceRoleWithDefaults()),
		[]string{"golf"},
		device_type.New(netbox.NewDeviceTypeWithDefaults()),
		site.New(netbox.NewSiteWithDefaults()),
		tenant.New(n),
	)
	assert.NoError(t, e)
	assert.String(t, "/api/extras/tags/", s.Request(0).URL.Path)
	sent := s.BodyObject(1)
	assert.Any(t, float64(13), sent[constant.TenantKind])
	assert.Any(
		t,
		[]any{map[string]any{"name": "golf", "slug": "golf"}},
		sent["tags"],
	)
}

func TestDeleteDeviceSendsDelete(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	assert.NoError(t, netbox_tester.New(t, s.URL).DeleteDevice(t.Context(), 3))
	assert.String(t, http.MethodDelete, s.Last().Method)
	assert.String(t, "/api/dcim/devices/3/", s.Last().URL.Path)
}

func TestUpdateSerialPatchesFoundDevice(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			constant.FixtureDeviceList,
			constant.FixtureDevice,
		),
	)
	_, e := netbox_tester.New(t, s.URL).UpdateSerial(
		t.Context(),
		"bravo",
		"kilo",
	)
	assert.NoError(t, e)
	assert.String(t, http.MethodPatch, s.Last().Method)
	assert.String(t, "/api/dcim/devices/3/", s.Last().URL.Path)
	assert.Any(t, "kilo", netbox_tester.SentBody(t, s)["serial"])
}

func TestUnsetSerialPatchesEmptySerial(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			constant.FixtureDeviceList,
			constant.FixtureDevice,
		),
	)
	_, e := netbox_tester.New(t, s.URL).UnsetSerial(t.Context(), "bravo")
	assert.NoError(t, e)
	assert.String(t, http.MethodPatch, s.Last().Method)
	assert.Any(t, "", netbox_tester.SentBody(t, s)["serial"])
}
