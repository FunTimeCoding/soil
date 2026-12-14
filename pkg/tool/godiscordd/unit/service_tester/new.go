package service_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	result := &Tester{
		Discord:  mock_client.New(7, "kilo"),
		Reporter: memory.New(),
		option:   option.New(),
		t:        t,
	}
	result.option.Discord = func() face.DiscordClient { return result.Discord }
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
