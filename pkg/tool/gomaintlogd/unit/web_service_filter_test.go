package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	"net/http"
	"testing"
)

func TestEntriesFilterOverRest(t *testing.T) {
	c := base.New(t).GeneratedClient()
	x := context.Background()
	system1 := "worker1"
	system2 := "worker2"
	service1 := "nginx"
	service2 := "postgres"
	user1 := "alice"
	user2 := "bob"
	desc := "test"

	for _, b := range []client.PostEntryJSONRequestBody{
		{
			Action:      "restart",
			Actor:       user1,
			System:      &system1,
			Service:     &service1,
			Description: &desc,
		},
		{
			Action:      "backup",
			Actor:       user2,
			System:      &system2,
			Service:     &service2,
			Description: &desc,
		},
		{
			Action:      "deploy",
			Actor:       user1,
			System:      &system2,
			Service:     &service1,
			Description: &desc,
		},
	} {
		_, e := c.PostEntryWithResponse(x, b)
		assert.FatalOnError(t, e)
	}

	all, e := c.GetEntriesWithResponse(x, &client.GetEntriesParams{})
	assert.FatalOnError(t, e)
	assert.Count(t, 3, *all.JSON200)
	entries, e := c.GetEntriesWithResponse(
		x,
		&client.GetEntriesParams{
			Actor:   &user1,
			System:  &system2,
			Service: &service1,
		},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, *entries.JSON200)
	assert.String(t, "deploy", (*entries.JSON200)[0].Action)
	none, e := c.GetEntriesWithResponse(
		x,
		&client.GetEntriesParams{Actor: new("nobody")},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, none.StatusCode())
	assert.Count(t, 0, *none.JSON200)
}

func TestEntriesRefuseLimitOfZeroOverRest(t *testing.T) {
	c := base.New(t).GeneratedClient()
	r, e := c.GetEntriesWithResponse(
		context.Background(),
		&client.GetEntriesParams{Limit: new(0)},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
}
