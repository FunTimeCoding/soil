package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/service_tester"
	"testing"
)

func TestInventoryKeepsToItsTenants(t *testing.T) {
	o := service_tester.New(t)
	service_tester.SeedTenantHosts(o.Source)
	i, e := o.Service().AnsibleInventory(
		t.Context(),
		constant.AnsibleField,
		"",
		"golf",
	)
	assert.FatalOnError(t, e)
	m := i.Markup()
	assert.StringContains(t, "alfa:", m)
	assert.StringContains(t, "charlie:", m)
	assert.StringNotContains(t, "bravo:", m)
	assert.StringNotContains(t, "delta:", m)
}

func TestInventoryTakesSeveralTenants(t *testing.T) {
	o := service_tester.New(t)
	service_tester.SeedTenantHosts(o.Source)
	i, e := o.Service().AnsibleInventory(
		t.Context(),
		constant.AnsibleField,
		"",
		"golf, hotel",
	)
	assert.FatalOnError(t, e)
	m := i.Markup()
	assert.StringContains(t, "bravo:", m)
	assert.StringNotContains(t, "delta:", m)
}

func TestInventoryWithoutTenantKeepsEveryHost(t *testing.T) {
	o := service_tester.New(t)
	service_tester.SeedTenantHosts(o.Source)
	i, e := o.Service().AnsibleInventory(
		t.Context(),
		constant.AnsibleField,
		"",
		"",
	)
	assert.FatalOnError(t, e)
	m := i.Markup()

	for _, host := range []string{"alfa:", "bravo:", "charlie:", "delta:"} {
		assert.StringContains(t, host, m)
	}
}
