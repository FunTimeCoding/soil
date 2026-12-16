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

func TestDependencyTableLinksCallerAndPlace(t *testing.T) {
	d := dependency.New("alfa", "romeo", "203.0.113.7")
	d.PlaceKind = "dcim.device"
	d.PlaceName = constant.FixtureDeviceNode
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
	assert.True(t, strings.Contains(b.String(), `href="/placements?name=alfa"`))
	assert.True(t, strings.Contains(b.String(), `href="/places/device/golf"`))
	assert.True(t, strings.Contains(b.String(), ">resting<"))
}

func TestDependencyTableLeavesPlaceOutOnPlacePage(t *testing.T) {
	d := dependency.New("alfa", "romeo", "203.0.113.7")
	d.PlaceName = constant.FixtureDeviceNode
	var b bytes.Buffer
	assert.FatalOnError(
		t,
		component.DependencyTable(
			[]*dependency.Dependency{d},
			false,
			constant.NothingDialed,
		).Render(&b),
	)
	assert.False(t, strings.Contains(b.String(), constant.PlaceHeader))
	assert.False(t, strings.Contains(b.String(), ">resting<"))
}
