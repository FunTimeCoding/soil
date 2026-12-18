package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"testing"
)

func TestCountedSpellsOneSingular(t *testing.T) {
	assert.String(
		t,
		"1 workload",
		component.Counted(1, constant.WorkloadWord, constant.WorkloadsWord),
	)
}

func TestCountedSpellsEverythingElsePlural(t *testing.T) {
	assert.String(
		t,
		"0 leases",
		component.Counted(0, constant.LeaseWord, constant.LeasesWord),
	)
	assert.String(
		t,
		"52 leases",
		component.Counted(52, constant.LeaseWord, constant.LeasesWord),
	)
}

func TestWordCarriesNoCount(t *testing.T) {
	assert.String(
		t,
		"host",
		component.Word(1, constant.HostWord, constant.HostsWord),
	)
	assert.String(
		t,
		"hosts",
		component.Word(4, constant.HostWord, constant.HostsWord),
	)
}
