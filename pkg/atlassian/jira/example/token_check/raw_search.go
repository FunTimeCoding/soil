package token_check

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func rawSearch(
	x context.Context,
	host string,
	user string,
	token string,
	project string,
) {
	rawGet(
		x,
		locator.New(host).Path("rest/api/2/search/jql").Set(
			constant.JiraQueryKey,
			fmt.Sprintf("project = %s ORDER BY updated DESC", project),
		).Set(constant.JiraMaximumResultsKey, "1").String(),
		user,
		token,
	)
}
