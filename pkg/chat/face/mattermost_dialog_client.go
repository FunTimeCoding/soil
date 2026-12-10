package face

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

type MattermostDialogClient interface {
	MustOpenDialog(
		x context.Context,
		v model.OpenDialogRequest,
	)
	MustSubmitDialog(
		x context.Context,
		v model.SubmitDialogRequest,
	) *model.SubmitDialogResponse
	OpenDialog(
		x context.Context,
		v model.OpenDialogRequest,
	) error
	SubmitDialog(
		x context.Context,
		v model.SubmitDialogRequest,
	) (*model.SubmitDialogResponse, error)
}
