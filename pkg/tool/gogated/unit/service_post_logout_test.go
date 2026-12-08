package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func TestPostLogoutLocatorOnlyAtRegisteredOrigin(t *testing.T) {
	b := base.New(t)
	r, e := b.Service().RegisterClient(
		register_client.NewFleetRequest(
			"",
			[]string{"https://alfa.example/callback"},
			nil,
			nil,
		),
	)
	assert.FatalOnError(t, e)
	back := func(
		client string,
		locator string,
	) string {
		result, f := b.Service().PostLogoutLocator(client, locator)
		assert.FatalOnError(t, f)

		return result
	}
	assert.String(
		t,
		"https://alfa.example/",
		back(r.ClientIdentifier, "https://alfa.example/"),
	)
	assert.String(
		t,
		"https://alfa.example/entries",
		back(r.ClientIdentifier, "https://alfa.example/entries"),
	)
	assert.String(t, "", back(r.ClientIdentifier, "https://bravo.example/"))
	assert.String(t, "", back(r.ClientIdentifier, "http://alfa.example/"))
	assert.String(t, "", back(r.ClientIdentifier, webConstant.RootPath))
	assert.String(t, "", back(r.ClientIdentifier, ""))
	assert.String(t, "", back("missing", "https://alfa.example/"))
	assert.String(t, "", back("", "https://alfa.example/"))
}
