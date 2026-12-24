package mock_client

import (
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
)

func importPage(r *response.Page) *page.Page {
	return page.New(r, "https://mock.atlassian.net")
}
