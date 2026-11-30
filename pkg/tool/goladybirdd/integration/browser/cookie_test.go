//go:build browser

package browser

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/integration/ladybird/cookie_server"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/integration/browser/browser_tester"
	"net/url"
	"testing"
	"time"
)

func TestLiveCleanDeletesClosedSite(t *testing.T) {
	b := browser_tester.New(t)
	v := b.Served(mock_client.New(t), memory.New())
	c := v.Connect(t)
	alfa := cookie_server.New(t)
	bravo := cookie_server.New(t)
	first := b.FirstTab()
	second := b.OpenTab()
	c.MustCallTool(
		constant.Navigate,
		map[string]any{
			"url":    bravo.HostLocator("localhost", "/set"),
			"tab_id": second,
		},
	)
	c.MustCallTool(
		constant.Navigate,
		map[string]any{
			"url":    bravo.HostLocator("localhost", "/visit"),
			"tab_id": first,
		},
	)
	c.MustCallTool(
		constant.Navigate,
		map[string]any{"url": alfa.Locator("/set"), "tab_id": first},
	)
	mark := len(alfa.Seen())
	b.CloseTab(first)
	time.Sleep(constant.FixtureCleanDelay + 3*time.Second)
	assert.Strings(t, []string{}, alfa.Seen()[mark:])
	c.MustCallTool(
		constant.Navigate,
		map[string]any{
			"url":    bravo.HostLocator("localhost", "/check"),
			"tab_id": second,
		},
	)
	seen := bravo.Seen()
	assert.String(t, "/check cookie=[plain=1; hidden=2]", seen[len(seen)-1])
	c.MustCallTool(
		constant.Navigate,
		map[string]any{"url": alfa.Locator("/check"), "tab_id": second},
	)
	seen = alfa.Seen()
	assert.String(t, "/check cookie=[]", seen[len(seen)-1])
}

func TestLiveCleanSparesWhitelistedSite(t *testing.T) {
	b := browser_tester.New(t)
	v := b.Served(mock_client.New(t), memory.New())
	c := v.Connect(t)
	v.PostBody(
		t,
		constant.KeepPath,
		url.Values{constant.DomainField: {"localhost"}},
	)
	bravo := cookie_server.New(t)
	first := b.FirstTab()
	second := b.OpenTab()
	c.MustCallTool(
		constant.Navigate,
		map[string]any{
			"url":    bravo.HostLocator("localhost", "/set"),
			"tab_id": second,
		},
	)
	b.CloseTab(second)
	time.Sleep(constant.FixtureCleanDelay + 3*time.Second)
	c.MustCallTool(
		constant.Navigate,
		map[string]any{
			"url":    bravo.HostLocator("localhost", "/check"),
			"tab_id": first,
		},
	)
	seen := bravo.Seen()
	assert.String(t, "/check cookie=[plain=1; hidden=2]", seen[len(seen)-1])
}
