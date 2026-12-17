package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/alertmanager_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestPostSilenceSendsItsAuthor(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"silenceID":"alfa"}`),
		upstream_server.WithObject(),
	)
	identifier, e := alertmanager_tester.New(
		t,
		s.URL,
		alertmanager.WithAuthor("bravo"),
	).PostSilence(
		t.Context(),
		"",
		"charlie",
		"",
		assert.NewMinute(0),
		assert.NewMinute(10),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", identifier)
	assert.StringContains(t, `"createdBy":"bravo"`, s.LastBody())
}

func TestPostSilenceRefusesMissingAuthor(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithObject())
	_, e := alertmanager_tester.New(t, s.URL).PostSilence(
		t.Context(),
		"",
		"charlie",
		"",
		assert.NewMinute(0),
		assert.NewMinute(10),
	)
	assert.Error(t, e)
	assert.Integer(t, 0, s.Count())
}
