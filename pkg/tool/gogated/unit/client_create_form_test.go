package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/web/client_page"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/url"
	"testing"
)

func TestCreateFormOffersFleetScopes(t *testing.T) {
	page := web_tester.New(t).Render(client_page.CreateForm(url.Values{}, ""))
	assert.StringContains(t, `value="openid offline profile email"`, page)
}
