package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/mattermost/mattermost/server/public/model"
	"testing"
)

func TestMockListsAndDeletesChannelsPosts(t *testing.T) {
	m := mock_client.New("charlie")
	m.AddChannelPost("alfa", "bravo")
	m.AddChannelPost("delta", "echo")
	posts, e := m.RecentPosts(
		t.Context(),
		m.MustChannel(t.Context(), channel_query.New().Name("alfa")),
		0,
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, posts)
	assert.String(t, "bravo", posts[0].Raw.Id)
	assert.FatalOnError(t, m.DeletePost(t.Context(), posts[0].Raw))
	assert.True(t, not_found.Is(m.DeletePost(t.Context(), posts[0].Raw)))
	_, f := m.FindPost(t.Context(), "echo")
	assert.FatalOnError(t, f)
}

func TestMockPostsToLookedUpChannelByIdentifier(t *testing.T) {
	m := mock_client.New("charlie")

	for _, h := range []*model.Channel{
		m.MustChannel(t.Context(), channel_query.New().Name("alfa")),
		m.MustChannel(t.Context(), channel_query.New().Identifier("alfa")),
	} {
		m.MustPostSimple(t.Context(), h, "bravo")
	}

	assert.Count(t, 2, m.Posted)

	for _, p := range m.Posted {
		assert.String(t, "alfa", p.ChannelId)
		assert.String(t, "bravo", p.Message)
	}
}
