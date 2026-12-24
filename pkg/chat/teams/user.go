package teams

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/teams/response"
	"github.com/funtimecoding/soil/pkg/chat/teams/user"
	microsoftConstant "github.com/funtimecoding/soil/pkg/microsoft/constant"
	"net/url"
)

func (c *Client) User(
	x context.Context,
	identifier string,
) (*user.User, error) {
	var result response.User

	if e := c.graph.Get(
		x,
		fmt.Sprintf(constant.TeamsUserPath, url.PathEscape(identifier)),
		url.Values{microsoftConstant.SelectFilter: {constant.TeamsUserFields}},
		&result,
	); e != nil {
		return nil, e
	}

	return importUser(&result), nil
}
