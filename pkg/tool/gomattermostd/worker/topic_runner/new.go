package topic_runner

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
	"github.com/mattermost/mattermost/server/public/model"
)

func New(
	c face.MattermostClient,
	g *peer.Guard,
	o *option.Monitor,
	l *logger.Logger,
	r soilFace.Reporter,
) *Runner {
	result := &Runner{
		client:               c,
		guard:                g,
		configuration:        o,
		logger:               l,
		channelCache:         make(map[string]*model.Channel),
		lastCheckMillisecond: make(map[string]int64),
	}
	result.clock = operation_clock.New(
		constant.TopicPollClock,
		result.poll,
		l,
		r,
		o.Interval,
	)

	return result
}
