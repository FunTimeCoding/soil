package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"strings"
	"testing"
)

func TestDependencyTableLinksCallerAndHost(t *testing.T) {
	d := dependency.New("alfa", "romeo", "203.0.113.7")
	d.HostKind = "dcim.device"
	d.HostName = constant.FixtureDeviceNode
	d.Resting = true
	var b bytes.Buffer
	assert.FatalOnError(
		t,
		component.DependencyTable(
			[]*dependency.Dependency{d},
			true,
			constant.NothingDepends,
		).Render(&b),
	)
	assert.True(t, strings.Contains(b.String(), `href="/workloads?name=alfa"`))
	assert.True(t, strings.Contains(b.String(), `href="/hosts/device/golf"`))
	assert.True(t, strings.Contains(b.String(), ">resting<"))
}

func TestDependencyTableLeavesHostOutOnHostPage(t *testing.T) {
	d := dependency.New("alfa", "romeo", "203.0.113.7")
	d.HostName = constant.FixtureDeviceNode
	var b bytes.Buffer
	assert.FatalOnError(
		t,
		component.DependencyTable(
			[]*dependency.Dependency{d},
			false,
			constant.NothingDialed,
		).Render(&b),
	)
	assert.False(t, strings.Contains(b.String(), constant.HostHeader))
	assert.False(t, strings.Contains(b.String(), ">resting<"))
}
