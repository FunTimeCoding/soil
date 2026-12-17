package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	ollamaMock "github.com/funtimecoding/soil/pkg/generative/ollama/mock_client"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomattermost"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/generated/client"
	"strings"
	"testing"
	"time"
)

func TestEachThreadCarriesSummaryOfItsOwnLog(t *testing.T) {
	c := mock_client.New()
	c.Unresolved["juliett"] = []client.Thread{
		{Root: client.Post{Username: "lima", Message: "alfa is down"}},
		{Root: client.Post{Username: "mike", Message: "bravo is slow"}},
	}
	o := ollamaMock.New()
	o.Respond = func(prompt string) string {
		if strings.Contains(prompt, "alfa is down") {
			return "kilo"
		}

		return "papa"
	}
	result, e := gomattermost.Summarize(
		t.Context(),
		c,
		o,
		"juliett",
		time.Now(),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, result)
	assert.String(t, "alfa is down", result[0].Thread.Root.Message)
	assert.String(t, "kilo", result[0].Summary)
	assert.String(t, "bravo is slow", result[1].Thread.Root.Message)
	assert.String(t, "papa", result[1].Summary)
	assert.Count(t, 2, o.Prompts)
	assert.StringContains(
		t,
		"Summarize this tech support chat thread.",
		o.Prompts[0],
	)
}

func TestNothingUnresolvedIsEmptyList(t *testing.T) {
	c := mock_client.New()
	c.Unresolved["juliett"] = []client.Thread{}
	o := ollamaMock.New()
	result, e := gomattermost.Summarize(
		t.Context(),
		c,
		o,
		"juliett",
		time.Now(),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "[]", string(notation.Marshal(result)))
	assert.Count(t, 0, o.Prompts)
}

func TestUnavailableModelIsReturnedAsError(t *testing.T) {
	c := mock_client.New()
	c.Unresolved["juliett"] = []client.Thread{
		{Root: client.Post{Username: "lima", Message: "alfa is down"}},
	}
	o := ollamaMock.New()
	o.Failure = errors.New("foxtrot")
	result, e := gomattermost.Summarize(
		t.Context(),
		c,
		o,
		"juliett",
		time.Now(),
	)
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "foxtrot", e.Error())
	assert.Nil(t, result)
	assert.Count(t, 1, o.Prompts)
}

func TestFailedThreadListAsksModelNothing(t *testing.T) {
	c := mock_client.New()
	c.Failure = errors.New("foxtrot")
	o := ollamaMock.New()
	_, e := gomattermost.Summarize(t.Context(), c, o, "juliett", time.Now())
	assert.Error(t, e)
	assert.Count(t, 0, o.Prompts)
}

func TestInterruptedSummaryNeverPromptsModel(t *testing.T) {
	c := mock_client.New()
	c.Unresolved["juliett"] = []client.Thread{
		{Root: client.Post{Username: "lima", Message: "alfa is down"}},
	}
	o := ollamaMock.New()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := gomattermost.Summarize(x, c, o, "juliett", time.Now())
	assert.True(t, soilErrors.Canceled(e))
	assert.Count(t, 0, o.Prompts)
}
