package mock_client

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
)

func New() *Client {
	result := &Client{
		results:     make(map[string]json.RawMessage),
		refusals:    make(map[string]error),
		navigations: make(map[string][]*message.Reply),
		intercepts:  make(map[string]string),
		image:       []byte("png"),
	}

	return result
}
