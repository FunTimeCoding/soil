package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"testing"
)

func TestLabelCollectsOnObjectCarryingIt(t *testing.T) {
	c := collector_tester.New(t)
	f := c.NetboxClient()
	collector_tester.AddDevice(
		f,
		72,
		"kilo",
		collector_tester.Labels("service.lighting", "mesh"),
	)
	v := c.CollectLabels(f)
	assert.Count(t, 1, v)
	assert.String(t, "lighting", v[0].Name)
	assert.String(t, "kilo", v[0].HostName)
	assert.String(t, "dcim.device", v[0].HostKind)
	assert.String(t, "netbox", v[0].Source)
}

func TestLabelCollectsVirtualMachinesToo(t *testing.T) {
	c := collector_tester.New(t)
	f := c.NetboxClient()
	collector_tester.AddMachine(
		f,
		2,
		constant.FixtureVirtualMachineNode,
		collector_tester.Labels("service.ingress", "front ingress"),
	)
	v := c.CollectLabels(f)
	assert.Count(t, 1, v)
	assert.String(t, "ingress", v[0].Name)
	assert.String(t, "virtualization.virtualmachine", v[0].HostKind)
}

func TestLabelTakesOneRowPerResponsibility(t *testing.T) {
	c := collector_tester.New(t)
	f := c.NetboxClient()
	collector_tester.AddDevice(
		f,
		72,
		"kilo",
		collector_tester.Labels(
			"service.lighting",
			"mesh",
			"service.scenes",
			"evening",
			"owner",
			"admin",
		),
	)
	v := c.CollectLabels(f)
	assert.Count(t, 2, v)
}

func TestLabelSkipsObjectsWithoutServiceLabels(t *testing.T) {
	c := collector_tester.New(t)
	f := c.NetboxClient()
	collector_tester.AddDevice(
		f,
		41,
		"delta",
		collector_tester.Labels("owner", "admin"),
	)
	collector_tester.AddDevice(f, 70, "lima", nil)
	assert.Count(t, 0, c.CollectLabels(f))
}
