package face

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

type AccessClient interface {
	Domains(x context.Context) (proxmox.Domains, error)
	Domain(
		x context.Context,
		name string,
	) (*proxmox.Domain, error)
	Groups(x context.Context) (proxmox.Groups, error)
	Group(
		x context.Context,
		name string,
	) (*proxmox.Group, error)
	Pools(x context.Context) ([]*proxmox.Pool, error)
	Pool(
		x context.Context,
		name string,
	) (*proxmox.Pool, error)
	Roles(x context.Context) ([]*proxmox.Role, error)
	Role(
		x context.Context,
		name string,
	) (*proxmox.Permission, error)
	Users(x context.Context) ([]*proxmox.User, error)
	User(
		x context.Context,
		name string,
	) (*proxmox.User, error)
	MustDomains(x context.Context) proxmox.Domains
	MustDomain(
		x context.Context,
		name string,
	) *proxmox.Domain
	MustGroups(x context.Context) proxmox.Groups
	MustGroup(
		x context.Context,
		name string,
	) *proxmox.Group
	MustPools(x context.Context) []*proxmox.Pool
	MustPool(
		x context.Context,
		name string,
	) *proxmox.Pool
	MustRoles(x context.Context) []*proxmox.Role
	MustRole(
		x context.Context,
		name string,
	) *proxmox.Permission
	MustUsers(x context.Context) []*proxmox.User
	MustUser(
		x context.Context,
		name string,
	) *proxmox.User
}
