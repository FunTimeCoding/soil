package grant_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/grant"
)

func (r *Tester) Check(command string) (string, []string) {
	r.t.Helper()
	g := grant.New(r.t.Context(), r.Mock, r.Session)

	return guard.GrantedBlockReason("darwin", command, g), g.Asks()
}
