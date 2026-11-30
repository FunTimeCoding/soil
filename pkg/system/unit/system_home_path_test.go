package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"testing"
)

func TestHomePathJoinsOntoHome(t *testing.T) {
	assert.String(
		t,
		"/home/alfa/.config/bravo",
		system.HomePath("/home/alfa", constant.ConfigurationPath, "bravo"),
	)
}

func TestHomePathRefusesEmptyHome(t *testing.T) {
	assert.PanicContains(
		t,
		"home directory is not absolute",
		func() { system.HomePath("", constant.ConfigurationPath) },
	)
}

func TestHomePathRefusesRelativeHome(t *testing.T) {
	assert.PanicContains(
		t,
		"home directory is not absolute",
		func() { system.HomePath("alfa", constant.ConfigurationPath) },
	)
}
