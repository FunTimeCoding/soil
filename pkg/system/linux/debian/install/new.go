package install

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
)

func New(home string) *Client {
	return &Client{workDirectory: system.HomePath(home, constant.DownloadsPath)}
}
