package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/host_index_tester"
	"testing"
)

func TestAssignResolvesAddressToHolder(t *testing.T) {
	i := host_index_tester.NewIndex()
	i.Assign("198.51.100.4/24", "ECHO")
	p, okay := i.ResolveAddress("198.51.100.4")
	assert.True(t, okay)
	assert.String(t, "echo", p.Name)
}

func TestAssignKeepsPrimaryAddress(t *testing.T) {
	i := host_index_tester.NewIndex()
	i.Assign("198.51.100.8/24", constant.FixtureVirtualMachineNode)
	p, okay := i.ResolveAddress("198.51.100.8")
	assert.True(t, okay)
	assert.String(t, "delta", p.Name)
}

func TestAssignIgnoresUnknownHolder(t *testing.T) {
	i := host_index_tester.NewIndex()
	i.Assign("198.51.100.9/24", constant.FixtureHostname)
	_, okay := i.ResolveAddress("198.51.100.9")
	assert.False(t, okay)
}
