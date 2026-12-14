package channel_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context/channel"
	"github.com/funtimecoding/soil/pkg/identity"
	"testing"
)

func NewChannelServer(t *testing.T) *channel.Server {
	t.Helper()
	result := channel.New(
		identity.New("goclaude", "channel test", "goclaude [command]"),
		"",
		memory.New(),
	)
	t.Cleanup(result.Close)

	return result
}
