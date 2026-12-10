package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/service"
	"testing"
)

func TestServiceOwnerFindsUnmergedSpelling(t *testing.T) {
	assert.String(
		t,
		"foxtrot",
		service.Owner(
			map[string]string{"/lib/systemd/system/foxtrot.service": "foxtrot"},
			"/usr/lib/systemd/system/foxtrot.service",
		),
	)
}

func TestServiceOwnerFindsMergedSpelling(t *testing.T) {
	assert.String(
		t,
		"avahi-daemon",
		service.Owner(
			map[string]string{
				"/usr/lib/systemd/system/avahi-daemon.service": "avahi-daemon",
			},
			"/lib/systemd/system/avahi-daemon.service",
		),
	)
}

func TestServiceOwnerRefusesUnownedPath(t *testing.T) {
	assert.String(
		t,
		"",
		service.Owner(
			map[string]string{},
			"/etc/systemd/system/custom.service",
		),
	)
}
