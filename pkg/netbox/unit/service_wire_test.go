package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/service_change"
	"github.com/funtimecoding/soil/pkg/netbox/service_request"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestServiceReadsBriefAddressesParentAndOverride(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureServiceRecord),
	)
	v, e := netbox_tester.New(t, s.URL).ServiceByIdentifier(t.Context(), 4)
	assert.FatalOnError(t, e)
	assert.String(t, "/api/ipam/services/4/", s.Last().URL.Path)
	assert.String(t, "delta", v.Name)
	assert.String(t, "tcp", v.Protocol)
	assert.String(t, "alfa", v.Parent)
	assert.String(t, "dcim.device", v.ParentType)
	assert.Strings(t, []string{"192.0.2.7"}, v.Addresses)
	assert.String(t, "delta.example.org", v.DomainNameOverride)
}

func TestServiceCreateSendsParentAddressesAndOverride(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureServiceRecord),
	)
	r := service_request.New()
	r.ParentType = constant.DeviceObject
	r.ParentIdentifier = 3
	r.Name = "delta"
	r.Protocol = "tcp"
	r.Ports = []int32{8080}
	r.Addresses = []int64{7}
	r.DomainNameOverride = "delta.example.org"
	_, e := netbox_tester.New(t, s.URL).CreateService(t.Context(), r)
	assert.FatalOnError(t, e)
	assert.String(t, http.MethodPost, s.Last().Method)
	assert.Any(
		t,
		map[string]any{
			"parent_object_type": "dcim.device",
			"parent_object_id":   float64(3),
			"name":               "delta",
			"protocol":           "tcp",
			"ports":              []any{float64(8080)},
			"ipaddresses":        []any{float64(7)},
			"custom_fields": map[string]any{
				"dns_name_override": "delta.example.org",
			},
		},
		netbox_tester.SentBody(t, s),
	)
}

func TestServiceUpdateSendsOnlyChangeAndClearsOverrideWithNull(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureServiceRecord),
	)
	d := service_change.New()
	d.Ports = &[]int32{8080, 8443}
	d.DomainNameOverride = new("")
	_, e := netbox_tester.New(t, s.URL).UpdateService(t.Context(), 4, d)
	assert.FatalOnError(t, e)
	assert.String(t, http.MethodPatch, s.Last().Method)
	assert.Any(
		t,
		map[string]any{
			"ports":         []any{float64(8080), float64(8443)},
			"custom_fields": map[string]any{"dns_name_override": nil},
		},
		netbox_tester.SentBody(t, s),
	)
}

func TestServiceUnknownProtocolRefusedBeforeAsking(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithObject())
	r := service_request.New()
	r.Protocol = "icmp"
	_, e := netbox_tester.New(t, s.URL).CreateService(t.Context(), r)
	assert.True(t, validation.Is(e))
	assert.Integer(t, 0, s.Count())
}

func TestAddressUpdateSendsDomainName(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"id":7,"url":"https://netbox.example.org/api/ipam/ip-addresses/7/","display":"192.0.2.7/32","family":{"value":4,"label":"IPv4"},"address":"192.0.2.7/32","nat_outside":[],"dns_name":"alfa.example.org"}`,
		),
	)
	d := address_change.New()
	d.DomainName = new("alfa.example.org")
	v, e := netbox_tester.New(t, s.URL).UpdateAddress(t.Context(), 7, d)
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		map[string]any{"dns_name": "alfa.example.org"},
		netbox_tester.SentBody(t, s),
	)
	assert.String(t, "alfa.example.org", v.DomainName)
}
