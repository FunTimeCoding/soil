package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact"
	"github.com/funtimecoding/soil/pkg/netbox/contact_group"
	"github.com/funtimecoding/soil/pkg/netbox/contact_role"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
	"github.com/funtimecoding/soil/pkg/netbox/tenant_group"
)

type OrganizationClient interface {
	CreateDeviceRole(
		x context.Context,
		name string,
		virtualMachine bool,
	) (*device_role.Role, error)
	RenameDeviceRole(
		x context.Context,
		name string, newName string,
	) (*device_role.Role, error)
	CreateDeviceType(
		x context.Context,
		model string,
		m *manufacturer.Manufacturer,
	) (*device_type.Type, error)
	CreateLocation(
		x context.Context,
		name string,
		siteName string,
	) (*location.Location, error)
	CreateManufacturer(
		x context.Context,
		name string,
	) (*manufacturer.Manufacturer, error)
	CreatePlatform(
		x context.Context,
		name string,
	) (*platform.Platform, error)
	CreateSite(
		x context.Context,
		name string,
	) (*site.Site, error)
	CreateTenant(
		x context.Context,
		name string,
	) (*tenant.Tenant, error)
	DeviceRole(
		x context.Context,
		n string,
	) (*device_role.Role, error)
	DeviceRoles(x context.Context) ([]*device_role.Role, error)
	DeviceType(
		x context.Context,
		n string,
	) (*device_type.Type, error)
	DeviceTypes(x context.Context) ([]*device_type.Type, error)
	Locations(x context.Context) ([]*location.Location, error)
	Manufacturer(
		x context.Context,
		n string,
	) (*manufacturer.Manufacturer, error)
	Manufacturers(x context.Context) ([]*manufacturer.Manufacturer, error)
	Platforms(x context.Context) ([]*platform.Platform, error)
	Site(
		x context.Context,
		n string,
	) (*site.Site, error)
	Sites(x context.Context) ([]*site.Site, error)
	Tenant(
		x context.Context,
		n string,
	) (*tenant.Tenant, error)
	Tenants(x context.Context) ([]*tenant.Tenant, error)
	ContactGroups(x context.Context) ([]*contact_group.Group, error)
	ContactRoles(x context.Context) ([]*contact_role.Role, error)
	Contacts(x context.Context) ([]*contact.Contact, error)
	Location(
		x context.Context,
		n string,
	) (*location.Location, error)
	MustContactGroups(x context.Context) []*contact_group.Group
	MustContactRoles(x context.Context) []*contact_role.Role
	MustContacts(x context.Context) []*contact.Contact
	MustDeviceRole(
		x context.Context,
		n string,
	) *device_role.Role
	MustDeviceRoles(x context.Context) []*device_role.Role
	MustDeviceType(
		x context.Context,
		n string,
	) *device_type.Type
	MustDeviceTypes(x context.Context) []*device_type.Type
	MustLocations(x context.Context) []*location.Location
	MustManufacturers(x context.Context) []*manufacturer.Manufacturer
	MustPlatforms(x context.Context) []*platform.Platform
	MustSite(
		x context.Context,
		n string,
	) *site.Site
	MustSites(x context.Context) []*site.Site
	MustTenant(
		x context.Context,
		n string,
	) *tenant.Tenant
	MustTenantGroups(x context.Context) []*tenant_group.Group
	MustTenants(x context.Context) []*tenant.Tenant
	Platform(
		x context.Context,
		n string,
	) (*platform.Platform, error)
	SitesByName(
		x context.Context,
		n string,
	) ([]*site.Site, error)
	TenantGroups(x context.Context) ([]*tenant_group.Group, error)
}
