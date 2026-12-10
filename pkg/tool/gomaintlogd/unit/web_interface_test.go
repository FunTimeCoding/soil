package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	"net/http"
	"net/url"
	"testing"
)

func TestFilterWebInterface(t *testing.T) {
	s := base.New(t)
	s.ContextServer.PostBody(
		t,
		constant.AddEntryPath,
		url.Values{
			"action":      {"restart"},
			"actor":       {"alice"},
			"system":      {"worker1"},
			"service":     {"nginx"},
			"description": {"test"},
		},
	)
	s.ContextServer.PostBody(
		t,
		constant.AddEntryPath,
		url.Values{
			"action":      {"backup"},
			"actor":       {"bob"},
			"system":      {"worker2"},
			"service":     {"nginx"},
			"description": {"test"},
		},
	)
	b := s.ContextServer.Body(t, "/entries?system=worker1")
	assert.StringContains(t, "restart", b)
	assert.StringContains(t, "worker1", b)
	assert.StringContains(
		t,
		"backup",
		s.ContextServer.Body(t, fmt.Sprintf("/entries?actor=%s", "bob")),
	)
	assert.StringContains(
		t,
		"restart",
		s.ContextServer.Body(t, fmt.Sprintf("/entries?actor=%s", "alice")),
	)
	assert.StringContains(
		t,
		"No entries found",
		s.ContextServer.Body(t, "/entries?system=nonexistent"),
	)
}

func TestDashboardIsLive(t *testing.T) {
	body := base.New(t).ContextServer.Body(t, constant.DashboardPath)
	assert.StringContains(t, "sse-connect", body)
	assert.StringContains(t, "summary_strip", body)
	assert.StringContains(t, "recent", body)
}

func TestDashboardNoLongerPolls(t *testing.T) {
	assert.StringNotContains(
		t,
		"every 60s",
		base.New(t).ContextServer.Body(t, constant.DashboardPath),
	)
}

func TestWebInterface(t *testing.T) {
	s := base.New(t)
	assert.Integer(
		t,
		http.StatusOK,
		s.ContextServer.Status(t, constant.DashboardPath),
	)
	assert.Integer(
		t,
		http.StatusOK,
		s.ContextServer.Status(t, constant.EntriesPath),
	)
	assert.Integer(
		t,
		http.StatusOK,
		s.ContextServer.Status(t, constant.AddEntryPath),
	)
	assert.StringContains(
		t,
		"No entries found",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
	addBody := s.ContextServer.PostBody(
		t,
		constant.AddEntryPath,
		url.Values{
			"action":      {"restarted web server"},
			"actor":       {"jdoe"},
			"system":      {"worker1"},
			"service":     {"nginx"},
			"description": {"nginx was unresponsive, restarted"},
		},
	)
	assert.StringContains(t, "Entry added", addBody)
	assert.StringContains(t, "restarted web server", addBody)
	assert.StringContains(
		t,
		"restarted web server",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
	assert.StringContains(
		t,
		"jdoe",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
	assert.StringContains(
		t,
		"worker1",
		s.ContextServer.Body(t, constant.EntriesPath),
	)
	detail := s.ContextServer.Body(t, "/detail?id=1")
	assert.StringContains(t, "nginx was unresponsive, restarted", detail)
	assert.StringContains(t, "Edit", detail)
	assert.StringContains(t, "Delete", detail)
	assert.StringContains(t, "Permalink", detail)
	assert.StringContains(t, `href="/entry/1"`, detail)
	assert.Integer(t, http.StatusOK, s.ContextServer.Status(t, "/entry/1"))
	page := s.ContextServer.Body(t, "/entry/1")
	assert.StringContains(t, "nginx was unresponsive, restarted", page)
	assert.StringContains(t, "worker1", page)
	assert.Integer(
		t,
		http.StatusNotFound,
		s.ContextServer.Status(t, "/entry/9999"),
	)
	assert.StringContains(
		t,
		"This entry no longer exists",
		s.ContextServer.Body(t, "/entry/9999"),
	)
	assert.Integer(
		t,
		http.StatusNotFound,
		s.ContextServer.Status(t, "/entry/nonsense"),
	)
	edit := s.ContextServer.Body(t, "/edit?id=1")
	assert.StringContains(t, "restarted web server", edit)
	assert.StringContains(t, "Save", edit)
	editBody := s.ContextServer.PostBody(
		t,
		"/edit?id=1",
		url.Values{
			"action":      {"cleared and documented"},
			"system":      {"worker1"},
			"service":     {"nginx"},
			"description": {"nginx was unresponsive, restarted and documented"},
			"timestamp":   {"2026-03-19T10:00"},
		},
	)
	assert.StringContains(t, "cleared and documented", editBody)
	s.ContextServer.PostBody(t, "/delete?id=1", nil)
	assert.StringContains(
		t,
		"No entries found",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
}
