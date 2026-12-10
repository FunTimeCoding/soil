package mock_protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/snapshot"
)

func (p *Protocol) Snapshot(context.Context) ([]*snapshot.Node, error) {
	return nil, nil
}
