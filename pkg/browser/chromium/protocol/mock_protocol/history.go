package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/history"
)

func (p *Protocol) History(context.Context) (*history.Result, error) {
	return nil, nil
}
