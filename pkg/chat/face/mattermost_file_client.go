package face

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

type MattermostFileClient interface {
	File(
		x context.Context,
		identifier string,
	) ([]byte, error)
	FileInformation(
		x context.Context,
		identifier string,
	) (*model.FileInfo, error)
	UploadFile(
		x context.Context,
		h *model.Channel,
		name string,
		content []byte,
	) (*model.FileInfo, error)
}
