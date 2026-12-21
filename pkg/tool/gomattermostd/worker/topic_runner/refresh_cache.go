package topic_runner

import (
	"context"
	chatConstant "github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (r *Runner) refreshCache(x context.Context) error {
	var all []*model.ChannelWithTeamData

	for offset := 0; ; offset += chatConstant.MattermostMaxPerPage {
		page, e := r.client.AllChannels(
			x,
			chatConstant.MattermostMaxPerPage,
			offset,
		)

		if e != nil {
			return e
		}

		all = append(all, page...)

		if len(page) < chatConstant.MattermostMaxPerPage {
			break
		}
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	for _, c := range all {
		r.channelCache[c.Name] = &c.Channel
	}

	return nil
}
