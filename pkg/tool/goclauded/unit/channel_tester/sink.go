package channel_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context/channel"
	"github.com/funtimecoding/soil/pkg/generative/model_context/channel/mock_sink"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"testing"
)

func Sink(t *testing.T) (*channel.Server, *mock_sink.Sink) {
	t.Helper()
	k := mock_sink.New()
	result := channel.New(goclaudeConstant.Identity, "", memory.New()).
		WithSink(k)
	t.Cleanup(result.Close)

	return result, k
}
