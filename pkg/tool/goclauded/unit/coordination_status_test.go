package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"io"
	"testing"
	"time"
)

func TestStatusReportsNothingWhenSound(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("status surface")
	assert.StringContains(
		t,
		"Nothing inconsistent.",
		a.Client.MustCallTool(constant.Status, map[string]any{}),
	)
	c := s.RESTClient()
	response, e := c.GetStatusWithResponse(context.Background())
	assert.FatalOnError(t, e)
	assert.Count(t, 0, response.JSON200.Findings)
}

func TestStatusReportsFindingsAcrossSurfaces(t *testing.T) {
	s := base.New(t)
	assert.FatalOnError(
		t,
		s.Store.Store.PushQueue(
			"",
			"Nobody",
			constant.QueueTimeout,
			"orphaned",
		),
	)
	a := s.NewSession()
	a.Announce("status surface")
	result := a.Client.MustCallTool(constant.Status, map[string]any{})
	assert.StringContains(t, "unowned_queue", result)
	assert.StringContains(t, "Nobody", result)
	c := s.RESTClient()
	response, e := c.GetStatusWithResponse(context.Background())
	assert.FatalOnError(t, e)
	var unowned []client.FindingEntry

	for _, f := range response.JSON200.Findings {
		if f.Kind == constant.UnownedQueue {
			unowned = append(unowned, f)
		}
	}

	assert.Count(t, 1, unowned)
	assert.StringContains(t, "Nobody", unowned[0].Detail)
	page, f := s.ContextServer.UnsignedRequester(t).Exchange(
		t.Context(),
		s.ContextServer.Target(constant.StatusPath),
	)
	assert.FatalOnError(t, f)

	defer errors.PanicClose(page.Body)
	body, g := io.ReadAll(page.Body)
	assert.FatalOnError(t, g)
	assert.StringContains(t, "unowned_queue", string(body))
	assert.StringContains(t, "Nobody", string(body))
}

func TestStatusFindsNoMissingTranscriptForSessionWithOne(t *testing.T) {
	s := base.New(t, base.WithSessionFile("doomed", "some-slug"))
	s.Store.Advance(constant.CompleteTimeoutWindow + time.Minute)
	response, e := s.RESTClient().GetStatusWithResponse(t.Context())
	assert.FatalOnError(t, e)
	var missing []client.FindingEntry

	for _, f := range response.JSON200.Findings {
		if f.Kind == constant.MissingTranscriptKept {
			missing = append(missing, f)
		}
	}

	assert.Count(t, 0, missing)
}
