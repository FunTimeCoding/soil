package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) UploadAndPost(
	x context.Context,
	h *model.Channel,
	name string,
	content []byte,
	message string,
) (*model.Post, *model.FileInfo, error) {
	var file *model.FileInfo
	p, e := peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*model.Post, error) {
			var f error
			file, f = s.mattermost.UploadFile(y, h, name, content)

			if f != nil {
				return nil, f
			}

			return s.mattermost.Post(
				y,
				&model.Post{
					ChannelId: h.Id,
					Message:   message,
					FileIds:   []string{file.Id},
				},
			)
		},
	)

	if e != nil {
		return nil, nil, e
	}

	return p, file, nil
}
