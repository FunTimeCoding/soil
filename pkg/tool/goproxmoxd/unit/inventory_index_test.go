package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"testing"
)

func TestInventoryRejectsSharedIndex(t *testing.T) {
	e := proxmox_instance.ValidateIndexes(
		inventory.New[proxmox_instance.Instance](
			proxmox_instance.Instance{Name: "first", Index: 0},
			proxmox_instance.Instance{Name: "second", Index: 0},
		),
	)
	assert.Error(t, e)
	assert.StringContains(t, "used by both first and second", e.Error())
}

func TestInventoryAcceptsDistinctIndexes(t *testing.T) {
	i := inventory.New[proxmox_instance.Instance](
		proxmox_instance.Instance{Name: "first", Index: 0},
		proxmox_instance.Instance{Name: "second", Index: 1},
	)
	assert.NoError(t, proxmox_instance.ValidateIndexes(i))
	assert.Integer(t, 1, proxmox_instance.Index(i, "second"))
}

func TestInventorySingleInstanceNeedsNoIndex(t *testing.T) {
	assert.NoError(
		t,
		proxmox_instance.ValidateIndexes(
			inventory.New[proxmox_instance.Instance](
				proxmox_instance.Instance{Name: "only"},
			),
		),
	)
}
