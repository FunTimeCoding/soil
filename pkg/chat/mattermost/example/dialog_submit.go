package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/mattermost/mattermost/server/public/model"
)

func dialogSubmit(x context.Context, m *mattermost.Client) {
	m.MustSubmitDialog(
		x,
		model.SubmitDialogRequest{
			Type:       "",
			URL:        "",
			CallbackId: "",
			State:      "",
			UserId:     "",
			ChannelId:  m.DefaultChannel().Id,
			TeamId:     m.DefaultTeam().Id,
			Submission: nil,
			Cancelled:  false,
		},
	)
}
