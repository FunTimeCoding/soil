package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/network"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestCreateInterfaceSendsDeviceNameAndType(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusCreated),
		upstream_server.WithAnswer(constant.FixtureInterface),
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetId(3)
	i, e := netbox_tester.New(t, s.URL).CreateInterface(
		t.Context(),
		device.New(d),
		"lima",
		constant.Interface1000BaseT,
	)
	assert.NoError(t, e)
	assert.String(t, "lima", i.Name)
	assert.String(t, http.MethodPost, s.Last().Method)
	assert.String(t, "/api/dcim/interfaces/", s.Last().URL.Path)
	sent := netbox_tester.SentBody(t, s)
	assert.Any(t, float64(3), sent[constant.DeviceField])
	assert.Any(t, "lima", sent[constant.NameField])
	assert.Any(t, "1000base-t", sent["type"])
}

func TestAssignPhysicalAddressToInterface(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureMacRecord),
	)
	_, e := netbox_tester.New(t, s.URL).AssignInterfacePhysical(
		t.Context(),
		netbox_tester.PhysicalAddress(),
		netbox_tester.Interface(8),
	)
	assert.NoError(t, e)
	assert.String(t, "/api/dcim/mac-addresses/2602/", s.Last().URL.Path)
	sent := netbox_tester.SentBody(t, s)
	assert.Any(t, "dcim.interface", sent["assigned_object_type"])
	assert.Any(t, float64(8), sent["assigned_object_id"])
}

func TestUnassignPhysicalAddressSendsNull(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureMacRecord),
	)
	_, e := netbox_tester.New(t, s.URL).AssignInterfacePhysical(
		t.Context(),
		netbox_tester.PhysicalAddress(),
		nil,
	)
	assert.NoError(t, e)
	sent := netbox_tester.SentBody(t, s)
	assert.Any(t, nil, sent["assigned_object_type"])
	assert.Any(t, nil, sent["assigned_object_id"])
}

func TestEnsurePhysicalKeepsExistingAddress(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureMacList),
	)
	p, e := netbox_tester.New(t, s.URL).EnsurePhysical(
		t.Context(),
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.NoError(t, e)
	assert.Integer(t, 2602, int(p.Identifier))
	assert.Integer(t, 1, s.Count())
}

func TestEnsurePhysicalCreatesMissingAddress(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusOK, http.StatusCreated),
		upstream_server.WithAnswer(
			`{"count":0,"results":[]}`,
			constant.FixtureMacRecord,
		),
	)
	_, e := netbox_tester.New(t, s.URL).EnsurePhysical(
		t.Context(),
		network.PhysicalAddress("02:00:00:00:00:0b"),
	)
	assert.NoError(t, e)
	assert.String(t, http.MethodPost, s.Last().Method)
	assert.String(t, "/api/dcim/mac-addresses/", s.Last().URL.Path)
	assert.Any(
		t,
		"02:00:00:00:00:0b",
		netbox_tester.SentBody(t, s)["mac_address"],
	)
}

func TestCreateInterfacePhysicalSetsPrimaryAddress(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(
			http.StatusOK,
			http.StatusCreated,
			http.StatusOK,
		),
		upstream_server.WithAnswer(
			constant.FixtureMacList,
			constant.FixtureInterface,
			constant.FixtureMacRecord,
			constant.FixtureMacList,
			constant.FixtureInterfaceList,
			constant.FixtureMacRecord,
			constant.FixtureInterfaceList,
			constant.FixtureInterface,
		),
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetId(3)
	i, e := netbox_tester.New(t, s.URL).CreateInterfacePhysical(
		t.Context(),
		device.New(d),
		"lima",
		constant.Interface1000BaseT,
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.NoError(t, e)
	assert.String(t, "lima", i.Name)
	assert.Integer(t, 8, s.Count())
	assert.String(t, http.MethodPost, s.Request(1).Method)
	assert.String(t, "/api/dcim/interfaces/", s.Request(1).URL.Path)
	created := s.BodyObject(1)
	assert.Any(t, float64(3), created[constant.DeviceField])
	assert.Any(t, "lima", created[constant.NameField])
	assert.String(t, "/api/dcim/mac-addresses/2602/", s.Request(2).URL.Path)
	assigned := s.BodyObject(2)
	assert.Any(t, "dcim.interface", assigned["assigned_object_type"])
	assert.Any(t, float64(8), assigned["assigned_object_id"])
	assert.String(t, http.MethodPut, s.Last().Method)
	assert.String(t, "/api/dcim/interfaces/8/", s.Last().URL.Path)
	assert.Any(
		t,
		float64(2602),
		netbox_tester.SentBody(t, s)["primary_mac_address"],
	)
}

func TestUpdateInterfaceKeepsAddressAlreadyOnIt(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			constant.FixtureAssignedMacList,
			constant.FixtureInterfaceList,
			constant.FixtureInterfaceList,
			constant.FixtureInterface,
		),
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetId(3)
	_, e := netbox_tester.New(t, s.URL).UpdateInterface(
		t.Context(),
		device.New(d),
		"lima",
		constant.Interface1000BaseT,
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.NoError(t, e)
	assert.Integer(t, 4, s.Count())

	for i := range 3 {
		assert.String(t, http.MethodGet, s.Request(i).Method)
	}

	assert.String(t, "/api/dcim/interfaces/8/", s.Last().URL.Path)
}

func TestEnsurePhysicalPicksExactAmongSeveral(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureMacPairList),
	)
	p, e := netbox_tester.New(t, s.URL).EnsurePhysical(
		t.Context(),
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.NoError(t, e)
	assert.Integer(t, 2602, int(p.Identifier))
	assert.Integer(t, 1, s.Count())
}

func TestPhysicalAddressWithoutExactAmongSeveralIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureOtherMacPairList),
	)
	_, e := netbox_tester.New(t, s.URL).PhysicalAddress(
		t.Context(),
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.True(t, not_found.Is(e))
}

func TestDeletePhysicalSendsDelete(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	assert.NoError(
		t,
		netbox_tester.New(t, s.URL).DeletePhysical(t.Context(), 2602),
	)
	assert.String(t, http.MethodDelete, s.Last().Method)
	assert.String(t, "/api/dcim/mac-addresses/2602/", s.Last().URL.Path)
}
