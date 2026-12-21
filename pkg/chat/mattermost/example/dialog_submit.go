package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func dialogSubmit(x context.Context, m *mattermost.Client) {
	h, e := m.DefaultChannel(x)
	errors.Panic(e)
	t, f := m.DefaultTeam(x)
	errors.Panic(f)
	m.MustSubmitDialog(
		x,
		model.SubmitDialogRequest{
			Type:       "",
			URL:        "",
			CallbackId: "",
			State:      "",
			UserId:     "",
			ChannelId:  h.Id,
			TeamId:     t.Id,
			Submission: nil,
			Cancelled:  false,
		},
	)
}
