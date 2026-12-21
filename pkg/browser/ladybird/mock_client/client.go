package mock_client

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/call"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"sync"
)

type Client struct {
	Failure     error
	mutex       sync.Mutex
	contexts    []*response.Context
	results     map[string]json.RawMessage
	refusals    map[string]error
	navigations map[string][]*message.Reply
	event       func(*message.Reply)
	calls       []*call.Call
	typed       []string
	preloads    []*request.Preload
	tabs        int
	intercepts  map[string]string
	provided    []string
	cleared     []string
	image       []byte
	closed      bool
	setup       *ladybird_option.Option
	subscribed  []string
}
