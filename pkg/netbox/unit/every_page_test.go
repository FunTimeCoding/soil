package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/fixture"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"testing"
)

func TestDeviceRolesReadSinglePage(t *testing.T) {
	s := fixture.NewPagedServer([]string{"alfa"})
	defer s.Close()
	roles, e := netbox_tester.New(t, s.URL).DeviceRoles(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, roles)
}

func TestDeviceRolesFollowEveryPage(t *testing.T) {
	s := fixture.NewPagedServer([]string{"alfa", "bravo", "charlie"})
	defer s.Close()
	roles, e := netbox_tester.New(t, s.URL).DeviceRoles(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 3, roles)
	assert.String(t, "charlie", roles[2].Name)
}

func TestDeviceRolesRefuseFailedLaterPage(t *testing.T) {
	s := fixture.NewFailingPagedServer([]string{"alfa", "bravo", "charlie"}, 1)
	defer s.Close()
	_, e := netbox_tester.New(t, s.URL).DeviceRoles(t.Context())
	assert.Error(t, e)
}
