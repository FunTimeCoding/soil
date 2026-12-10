package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_bay_template"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item"
	"github.com/funtimecoding/soil/pkg/netbox/inventory_item_role"
	"github.com/funtimecoding/soil/pkg/netbox/module"
	"github.com/funtimecoding/soil/pkg/netbox/module_bay"
	"github.com/funtimecoding/soil/pkg/netbox/module_type"
	"github.com/funtimecoding/soil/pkg/netbox/module_type_profile"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_chassis"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_device_context"
)

type ModuleClient interface {
	DeviceBayTemplates(x context.Context) ([]*device_bay_template.Template, error)
	DeviceModuleBays(
		x context.Context,
		device string,
	) ([]*module_bay.Bay, error)
	InventoryItemRoles(x context.Context) ([]*inventory_item_role.Role, error)
	InventoryItems(x context.Context) ([]*inventory_item.Item, error)
	ModuleBays(x context.Context) ([]*module_bay.Bay, error)
	ModuleTypeProfiles(x context.Context) ([]*module_type_profile.Profile, error)
	ModuleTypes(x context.Context) ([]*module_type.Type, error)
	Modules(x context.Context) ([]*module.Module, error)
	MustDeviceBayTemplates(x context.Context) []*device_bay_template.Template
	MustDeviceModuleBays(
		x context.Context,
		device string,
	) []*module_bay.Bay
	MustInventoryItemRoles(x context.Context) []*inventory_item_role.Role
	MustInventoryItems(x context.Context) []*inventory_item.Item
	MustModuleBays(x context.Context) []*module_bay.Bay
	MustModuleTypeProfiles(x context.Context) []*module_type_profile.Profile
	MustModuleTypes(x context.Context) []*module_type.Type
	MustModules(x context.Context) []*module.Module
	MustVirtualChassis(x context.Context) []*virtual_chassis.Chassis
	MustVirtualDeviceContexts(x context.Context) []*virtual_device_context.Context
	VirtualChassis(x context.Context) ([]*virtual_chassis.Chassis, error)
	VirtualDeviceContexts(x context.Context) ([]*virtual_device_context.Context, error)
}
