package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/socket"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/mattermost/mattermost/server/public/model"
	"testing"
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
