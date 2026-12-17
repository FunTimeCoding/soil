package grant_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/grant"
)

func (r *Tester) CheckCancelled(command string) (string, []string) {
	r.t.Helper()
	x, cancel := context.WithCancel(r.t.Context())
	cancel()
	g := grant.New(x, r.Mock, r.Session)

	return guard.GrantedBlockReason("darwin", command, g), g.Asks()
}
