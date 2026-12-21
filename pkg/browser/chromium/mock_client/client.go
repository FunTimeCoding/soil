package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/browser/face"
	"sync"
)

type Client struct {
	tabs    []*tab.Tab
	pages   map[string]face.ChromiumProtocolClient
	closed  int
	started context.Context
	Failure error
	mutex   sync.Mutex
}
