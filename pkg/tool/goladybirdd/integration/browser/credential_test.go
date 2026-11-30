//go:build browser

package browser

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/time/wait_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/integration/browser/browser_tester"
	"strings"
	"testing"
	"time"
)

func TestCredentialOfferFillsLogin(t *testing.T) {
	b := browser_tester.New(t)
	k := mock_client.New(t)
	k.HostEntries["127.0.0.1"] = []client.Entry{
		{Identifier: "e1", Title: "Gate", User: "bravo@gate.example"},
	}
	k.Passwords["e1"] = "hunter2"
	r := memory.New()
	c := b.Served(k, r).Connect(t)
	evaluate := func(expression string) string {
		return c.MustCallTool(
			constant.Evaluate,
			map[string]any{"expression": expression},
		)
	}
	c.MustCallTool(
		constant.Navigate,
		map[string]any{"url": join.Empty(b.Site(), "/login")},
	)
	evaluate("document.getElementById('pass').focus()")
	wait_tester.Until(
		t,
		func() bool {
			return strings.Contains(
				evaluate("document.body.lastElementChild.tagName"),
				"DIV",
			)
		},
		10*time.Second,
	)
	b.Keys("")
	wait_tester.Until(
		t,
		func() bool {
			return strings.Contains(
				evaluate("document.getElementById('pass').value"),
				"hunter2",
			)
		},
		10*time.Second,
	)
	assert.StringContains(
		t,
		"bravo@gate.example",
		evaluate("document.getElementById('mail').value"),
	)
	assert.Count(t, 0, r.Events())
}
