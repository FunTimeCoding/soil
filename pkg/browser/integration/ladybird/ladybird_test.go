//go:build browser

package ladybird

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/integration/ladybird/cookie_server"
	"github.com/funtimecoding/soil/pkg/browser/integration/ladybird/intercept_tester"
	"github.com/funtimecoding/soil/pkg/browser/integration/ladybird/process_tester"
	"github.com/funtimecoding/soil/pkg/browser/ladybird"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"testing"
	"time"
)

func TestLadybirdCloseStopsBrowserOfStalledDriver(t *testing.T) {
	c := ladybird.New(ladybird_option.New())
	c.Start(t.Context())
	p := process_tester.New(t)
	driver := p.Driver(c.Address())
	browser := p.Browser(driver)
	p.Stall(driver)
	c.Close()
	assert.False(t, p.Alive(browser))
	assert.False(t, p.Alive(driver))
}

func TestLadybirdCleanerTabDeletesUnseen(t *testing.T) {
	site := cookie_server.New(t)
	o := intercept_tester.New(t)
	first := o.FirstTab()
	assert.NoError(
		t,
		o.Client.Navigate(t.Context(), first, site.Locator("/set")),
	)
	cleaner := o.CleanerTab()
	assert.NoError(t, o.Client.CloseTab(t.Context(), first))
	mark := len(site.Seen())
	o.DeleteSiteCookies(cleaner, site.Locator("/"))
	o.Release()
	assert.Strings(t, []string{}, site.Seen()[mark:])
	assert.NoError(
		t,
		o.Client.Navigate(t.Context(), cleaner, site.Locator("/check")),
	)
	seen := site.Seen()
	assert.String(t, "/check cookie=[]", seen[len(seen)-1])
}

func TestLadybirdCleanerTabDeletesPathCookieAtItsPath(t *testing.T) {
	site := cookie_server.New(t)
	o := intercept_tester.New(t)
	first := o.FirstTab()
	assert.NoError(
		t,
		o.Client.Navigate(t.Context(), first, site.Locator("/deep/set")),
	)
	assert.NoError(
		t,
		o.Client.Navigate(t.Context(), first, site.Locator("/deep/check")),
	)
	seen := site.Seen()
	assert.String(t, "/deep/check cookie=[deep=3]", seen[len(seen)-1])
	cleaner := o.CleanerTab()
	assert.NoError(t, o.Client.CloseTab(t.Context(), first))
	o.DeleteSiteCookies(cleaner, site.Locator("/deep"))
	o.Release()
	assert.NoError(
		t,
		o.Client.Navigate(t.Context(), cleaner, site.Locator("/deep/check")),
	)
	seen = site.Seen()
	assert.String(t, "/deep/check cookie=[]", seen[len(seen)-1])
}

func TestLadybirdFailedOpenStopsDriver(t *testing.T) {
	o := ladybird_option.New()
	o.ProfilePath = "/dev/null/profile"
	c := ladybird.New(o)
	defer c.Close()
	assert.Panic(t, func() { c.Start(t.Context()) })
	assert.True(t, process_tester.New(t).Absent(c.Address()))
}

func TestLadybirdProfilePathHoldsDatabase(t *testing.T) {
	o := ladybird_option.New()
	o.ProfilePath = filepath.Join(t.TempDir(), "profile")
	c := ladybird.New(o)
	c.Start(t.Context())
	c.Close()
	assert.True(
		t,
		system.FileExists(
			filepath.Join(
				o.ProfilePath,
				constant.LadybirdStorageDirectory,
				constant.LadybirdDatabaseFile,
			),
		),
	)
}

func TestLadybirdUnresolvableHostNotFound(t *testing.T) {
	c := ladybird.New(ladybird_option.New())
	c.Start(t.Context())
	t.Cleanup(c.Close)
	contexts, e := c.Tree(t.Context())
	assert.NoError(t, e)
	e = c.Navigate(t.Context(), contexts[0].Identifier, "https://host.invalid/")
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"browsingContext.navigate: page not loaded: https://host.invalid/",
		e.Error(),
	)
}

func TestLadybirdDrivesPage(t *testing.T) {
	events := make(chan *message.Reply, 64)
	o := ladybird_option.New()
	o.Event = func(r *message.Reply) { events <- r }
	c := ladybird.New(o)
	c.Start(t.Context())
	t.Cleanup(c.Close)
	contexts, e := c.Tree(t.Context())
	assert.NoError(t, e)
	context := contexts[0].Identifier
	assert.NoError(t, c.Subscribe(t.Context(), "log.entryAdded"))
	assert.NoError(
		t,
		c.Navigate(
			t.Context(),
			context,
			"data:text/html,<title>probe</title><h1>hello</h1>",
		),
	)
	result, e := c.Evaluate(
		t.Context(),
		context,
		"console.log('from test'); document.title",
	)
	assert.NoError(t, e)
	assert.String(t, `{"type":"string","value":"probe"}`, string(result))

	select {
	case r := <-events:
		assert.String(t, "log.entryAdded", r.Method)
		assert.StringContains(t, "from test", string(r.Parameters))
	case <-time.After(5 * time.Second):
		t.Fatal("no console event")
	}

	image, e := c.Screenshot(t.Context(), context)
	assert.NoError(t, e)
	assert.String(t, "\x89PNG", string(image[:4]))
	_, e = c.Evaluate(t.Context(), context, "missing.property")
	assert.True(t, validation.Is(e))
}
