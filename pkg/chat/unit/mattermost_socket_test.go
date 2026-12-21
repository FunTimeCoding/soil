package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/mock_socket"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/socket"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/mattermost/mattermost/server/public/model"
	"testing"
	"time"
)

func TestSocketThatCannotRefreshIsNotOpened(t *testing.T) {
	m := mock_client.New("alfa")
	m.Failure = unavailable.Format("mattermost restarting")
	s := socket.New(m, func(context.Context, *model.WebSocketEvent) {})
	defer s.Close()
	assert.True(t, unavailable.Is(s.Open(t.Context())))
}

func TestClosingSocketThatNeverOpenedIsQuiet(t *testing.T) {
	m := mock_client.New("alfa")
	socket.New(m, func(context.Context, *model.WebSocketEvent) {}).Close()
}

func TestMockWithoutSocketRefusesToOpenOne(t *testing.T) {
	m := mock_client.New("alfa")
	s := socket.New(m, func(context.Context, *model.WebSocketEvent) {})
	defer s.Close()
	assert.True(t, unavailable.Is(s.Open(t.Context())))
	assert.Nil(t, m.WebSocket())
}

func TestClosedMockRefusesSocket(t *testing.T) {
	m := mock_client.New("alfa")
	m.Close()
	e := m.RefreshSocket(t.Context())
	assert.Error(t, e)
	assert.False(t, unavailable.Is(e))
}

func TestSocketDispatchesPostPushedByMock(t *testing.T) {
	m := mock_client.New("alfa")
	k := mock_socket.New(t)
	m.UseSocket(k)
	received := make(chan *model.WebSocketEvent, 1)
	s := socket.New(
		m,
		func(_ context.Context, e *model.WebSocketEvent) { received <- e },
	)
	defer s.Close()
	assert.NoError(t, s.Open(t.Context()))
	x, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- s.Serve(x) }()
	k.Post("bravo", "charlie")

	select {
	case e := <-received:
		p := post.Decode(e)
		assert.String(t, "bravo", p.ChannelId)
		assert.String(t, "charlie", p.Message)
	case <-time.After(5 * time.Second):
		t.Fatal("the pushed post never reached dispatch")
	}

	stop()
	assert.NoError(t, <-ended)
}
