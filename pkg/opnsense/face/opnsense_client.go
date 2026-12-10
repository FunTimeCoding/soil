package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/alias"
	"github.com/funtimecoding/soil/pkg/opnsense/blocklist"
	"github.com/funtimecoding/soil/pkg/opnsense/forward"
	"github.com/funtimecoding/soil/pkg/opnsense/host"
	"github.com/funtimecoding/soil/pkg/opnsense/lease"
	"github.com/funtimecoding/soil/pkg/opnsense/log_entry"
	"github.com/funtimecoding/soil/pkg/opnsense/network_interface"
	"github.com/funtimecoding/soil/pkg/opnsense/pool"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
	"github.com/funtimecoding/soil/pkg/opnsense/rule"
	"github.com/funtimecoding/soil/pkg/opnsense/source_nat"
	"github.com/funtimecoding/soil/pkg/opnsense/state"
)

type OpnsenseClient interface {
	Leases(
		x context.Context,
		phrase string,
	) ([]*lease.Lease, error)
	Hosts(
		x context.Context,
		phrase string,
	) ([]*host.Host, error)
	Pools(
		x context.Context,
		phrase string,
	) ([]*pool.Pool, error)
	Rules(
		x context.Context,
		phrase string,
	) ([]*rule.Rule, error)
	Aliases(
		x context.Context,
		phrase string,
	) ([]*alias.Alias, error)
	SourceNatRules(
		x context.Context,
		phrase string,
	) ([]*source_nat.Rule, error)
	Forwards(
		x context.Context,
		phrase string,
	) ([]*forward.Forward, error)
	Blocklists(
		x context.Context,
		phrase string,
	) ([]*blocklist.Blocklist, error)
	Interfaces(x context.Context) ([]*network_interface.Interface, error)
	Log(
		x context.Context,
		limit int,
	) ([]*log_entry.Entry, error)
	States(
		x context.Context,
		phrase string,
	) ([]*state.State, error)
	AddHost(
		x context.Context,
		h *request.Host,
	) (string, error)
	SetHost(
		x context.Context,
		identifier string,
		h *request.Host,
	) error
	DeleteHost(
		x context.Context,
		identifier string,
	) error
	ReconfigureDnsmasq(x context.Context) error
	Reachable(x context.Context) error
	Address() string
	Close()
}
