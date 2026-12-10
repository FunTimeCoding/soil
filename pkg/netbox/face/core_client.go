package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/source"
	"github.com/funtimecoding/soil/pkg/netbox/system_number"
	"github.com/funtimecoding/soil/pkg/netbox/user"
	"github.com/funtimecoding/soil/pkg/netbox/user_group"
)

type CoreClient interface {
	MustSources(x context.Context) []*source.Source
	MustSystemNumbers(x context.Context) []*system_number.Number
	MustUserGroups(x context.Context) []*user_group.Group
	MustUsers(x context.Context) []*user.User
	Sources(x context.Context) ([]*source.Source, error)
	SystemNumbers(x context.Context) ([]*system_number.Number, error)
	UserGroups(x context.Context) ([]*user_group.Group, error)
	Users(x context.Context) ([]*user.User, error)
}
