package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response/local_return"
)

type SaltClient interface {
	AcceptKey(
		x context.Context,
		minion string,
	) ([]string, error)
	DeleteKey(
		x context.Context,
		minion string,
	) ([]string, error)
	Highstate(
		x context.Context,
		target string,
	) (map[string]local_return.LocalReturn, error)
	Job(
		x context.Context,
		identifier string,
	) (*response.Job, error)
	Jobs(x context.Context) ([]response.Job, error)
	Keys(x context.Context) (*response.KeysReturn, error)
	Local(
		x context.Context,
		glob string,
		function string,
		a []string,
	) (map[string]local_return.LocalReturn, error)
	LocalAsync(
		x context.Context,
		target string,
		function string,
		a []string,
	) (string, error)
	Login(x context.Context) error
	Minions(x context.Context) ([]response.Minion, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
