package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"net/http/httptest"
	"sync"
	"testing"
)

type Server struct {
	*httptest.Server
	t         *testing.T
	mutex     sync.Mutex
	sequence  snowflake.ID
	guilds    []*guildPayload
	messages  map[snowflake.ID][]*messagePayload
	members   map[snowflake.ID][]*memberPayload
	deleted   []snowflake.ID
	afters    []string
	created   []string
	reactions []string
	asked     chan<- struct{}
	release   <-chan struct{}
}
