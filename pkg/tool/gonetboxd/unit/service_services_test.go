package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_change"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/service_tester"
	"slices"
	"testing"
)

func TestCreateServiceResolvesParentAndAddress(t *testing.T) {
	o := service_tester.New(t)
	d := o.Source.SeedDevice("alfa")
	o.Source.SeedHostAddress(
		"alfa",
		"192.0.2.7/32",
		netboxConstant.InterfaceAddress,
		d.Identifier,
	)
	c := service_tester.Delta("alfa")
	c.Addresses = []string{"192.0.2.7"}
	c.DomainNameOverride = "delta.example.org"
	v, e := o.Service().CreateService(t.Context(), c)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", v.Parent)
	assert.String(t, "dcim.device", v.ParentType)
	assert.Strings(t, []string{"192.0.2.7"}, v.Addresses)
	assert.String(t, "delta.example.org", v.DomainNameOverride)
}

func TestCreateServiceOnVirtualMachine(t *testing.T) {
	o := service_tester.New(t)
	o.Source.SeedVirtualMachine("bravo")
	c := service_tester.Delta("")
	c.VirtualMachine = "bravo"
	v, e := o.Service().CreateService(t.Context(), c)
	assert.FatalOnError(t, e)
	assert.String(t, "bravo", v.Parent)
	assert.String(t, "virtualization.virtualmachine", v.ParentType)
}

func TestCreateServiceRefusesTwoParentsOrNone(t *testing.T) {
	o := service_tester.New(t)
	o.Source.SeedDevice("alfa")
	o.Source.SeedVirtualMachine("bravo")
	both := service_tester.Delta("alfa")
	both.VirtualMachine = "bravo"
	_, e := o.Service().CreateService(t.Context(), both)
	assert.True(t, validation.Is(e))
	_, f := o.Service().CreateService(t.Context(), service_tester.Delta(""))
	assert.True(t, validation.Is(f))
}

func TestCreateServiceRefusesAddressParentDoesNotHoldBeforeCreating(t *testing.T) {
	o := service_tester.New(t)
	o.Source.SeedDevice("alfa")
	c := service_tester.Delta("alfa")
	c.Addresses = []string{"192.0.2.9"}
	_, e := o.Service().CreateService(t.Context(), c)
	assert.True(t, validation.Is(e))
	assert.False(t, slices.Contains(o.Source.Calls(), "CreateService delta"))
}

func TestUpdateServiceResolvesAddressesAgainstItsParent(t *testing.T) {
	o := service_tester.New(t)
	d := o.Source.SeedDevice("alfa")
	o.Source.SeedHostAddress(
		"alfa",
		"192.0.2.7/32",
		netboxConstant.InterfaceAddress,
		d.Identifier,
	)
	c := service_tester.Delta("alfa")
	c.DomainNameOverride = "delta.example.org"
	created, e := o.Service().CreateService(t.Context(), c)
	assert.FatalOnError(t, e)
	change := service_change.New()
	change.Addresses = &[]string{"192.0.2.7"}
	change.DomainNameOverride = new("")
	v, f := o.Service().UpdateService(t.Context(), created.Identifier, change)
	assert.FatalOnError(t, f)
	assert.Strings(t, []string{"192.0.2.7"}, v.Addresses)
	assert.String(t, "", v.DomainNameOverride)
	assert.Count(t, 1, v.Ports)
	assert.Integer(t, 8080, int(v.Ports[0]))
}

func TestServicesFilterByParent(t *testing.T) {
	o := service_tester.New(t)
	o.Source.SeedDevice("alfa")
	o.Source.SeedVirtualMachine("bravo")
	_, e := o.Service().CreateService(t.Context(), service_tester.Delta("alfa"))
	assert.FatalOnError(t, e)
	c := service_tester.Delta("")
	c.VirtualMachine = "bravo"
	_, f := o.Service().CreateService(t.Context(), c)
	assert.FatalOnError(t, f)
	device, g := o.Service().Services(t.Context(), "alfa", "")
	assert.FatalOnError(t, g)
	assert.Count(t, 1, device)
	assert.String(t, "alfa", device[0].Parent)
	_, h := o.Service().Services(t.Context(), "alfa", "bravo")
	assert.True(t, validation.Is(h))
}
