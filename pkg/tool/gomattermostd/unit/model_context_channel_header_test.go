package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/mattermost_server"
	"testing"
)

func TestSetChannelHeaderPatchesOnlyHeader(t *testing.T) {
	s := base.New(t, mattermost_server.ChannelHeader, base.WithConnector())
	assert.StringContains(
		t,
		`"header": "[Charlie](https://server.test/charlie) | delta"`,
		s.Tools().MustCallTool(
			constant.SetChannelHeader,
			map[string]any{
				"channel_id": "alfa",
				"header":     "[Charlie](https://server.test/charlie) | delta",
			},
		),
	)
}

func TestSetChannelHeaderClearsWithEmptyHeader(t *testing.T) {
	s := base.New(t, mattermost_server.ChannelHeader, base.WithConnector())
	assert.StringContains(
		t,
		`"header": ""`,
		s.Tools().MustCallTool(
			constant.SetChannelHeader,
			map[string]any{"channel_id": "alfa", "header": ""},
		),
	)
}

func TestSetChannelHeaderNeedsChannel(t *testing.T) {
	s := base.New(t, mattermost_server.ChannelHeader, base.WithConnector())
	assert.StringContains(
		t,
		"channel_id or channel_name is required",
		s.Tools().MustCallToolError(
			constant.SetChannelHeader,
			map[string]any{"header": "echo"},
		),
	)
}
