package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost_client_tester"
	"github.com/mattermost/mattermost/server/public/model"
	"net/url"
	"testing"
	"time"
)

func TestPostsAfterLastPostAreEmpty(t *testing.T) {
	var asked url.Values
	r := mattermost_client_tester.New(
		t,
		mattermost_client_tester.EmptyChannel(&asked),
	)
	posts, e := r.Client().Posts(
		t.Context(),
		&model.Channel{Id: "alfa"},
		time.UnixMilli(9000),
	)
	assert.NoError(t, e)
	assert.Count(t, 0, posts)
}

func TestRecentPostsAsksForItsLimit(t *testing.T) {
	var asked url.Values
	r := mattermost_client_tester.New(
		t,
		mattermost_client_tester.EmptyChannel(&asked),
	)
	posts, e := r.Client().RecentPosts(
		t.Context(),
		&model.Channel{Id: "alfa"},
		1,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, posts)
	assert.String(t, "1", asked.Get("per_page"))
}

func TestRecentPostsWithoutLimitAsksForWholePage(t *testing.T) {
	var asked url.Values
	r := mattermost_client_tester.New(
		t,
		mattermost_client_tester.EmptyChannel(&asked),
	)
	_, e := r.Client().RecentPosts(t.Context(), &model.Channel{Id: "alfa"}, 0)
	assert.NoError(t, e)
	assert.String(t, "200", asked.Get("per_page"))
}

func TestRecentPostsAboveLimitAsksForWholePage(t *testing.T) {
	var asked url.Values
	r := mattermost_client_tester.New(
		t,
		mattermost_client_tester.EmptyChannel(&asked),
	)
	_, e := r.Client().RecentPosts(t.Context(), &model.Channel{Id: "alfa"}, 201)
	assert.NoError(t, e)
	assert.String(t, "200", asked.Get("per_page"))
}
