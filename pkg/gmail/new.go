package gmail

import "github.com/funtimecoding/soil/pkg/web/authorization/callback"

func New(directory string) *Client {
	return &Client{
		directory: directory,
		callback:  callback.NewEnvironment(false),
	}
}
