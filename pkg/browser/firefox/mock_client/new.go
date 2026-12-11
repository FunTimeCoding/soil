package mock_client

import (
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab_group"
	"github.com/funtimecoding/soil/pkg/failure"
)

func New() *Client {
	result := &Client{groups: map[int]*tab_group.Group{}, nextIdentifier: 1}
	result.failures = failure.New(result.Tabs)

	return result
}
