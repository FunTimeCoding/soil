package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
	"github.com/funtimecoding/soil/pkg/gitlab/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestProjectPathReadsOneProjectByItsFullPath(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(
			`{"id":7,"path":"bravo","namespace":{"path":"alfa"}}`,
		),
	)
	p, e := client_tester.Connect(t, s.URL).Project(
		t.Context(),
		project_query.New().Path("alfa/bravo"),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 7, int(p.Identifier))
	assert.String(
		t,
		"/api/v4/projects/alfa%2Fbravo",
		s.Last().URL.EscapedPath(),
	)
}
