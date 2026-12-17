package channel_query

import (
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

type Selection struct {
	Criterion  constant.MattermostChannelCriterion
	Identifier string
	Team       *model.Team
	Name       string
}
