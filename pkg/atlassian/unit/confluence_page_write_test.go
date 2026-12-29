package unit

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page/page_file"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/unit/atlassian_tester"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"path/filepath"
	"testing"
)

func TestDeletePageSendsDelete(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	assert.NoError(
		t,
		atlassian_tester.New(t).ConfluenceClient(s.URL).Delete(t.Context(), "9"),
	)
	assert.String(t, http.MethodDelete, s.Last().Method)
	assert.String(t, "/wiki/api/v2/pages/9", s.Last().URL.Path)
}

func TestImportPostsPageUnderParent(t *testing.T) {
	d := t.TempDir()
	system.WriteFile(
		filepath.Join(d, "charlie.json"),
		[]byte(page_file.New("Charlie", "delta").Encode()),
		0o600,
	)
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"results":[{"id":"1","name":"Alfa"}],"_links":{}}`,
			`{"results":[{"id":"1","name":"Alfa"}],"_links":{}}`,
			`{"results":[{"id":"5","title":"Bravo"}],"_links":{}}`,
			`{"id":"9","title":"Charlie"}`,
		),
	)
	p, e := atlassian_tester.New(t).ConfluenceClient(s.URL).Import(
		t.Context(),
		"Alfa",
		"Bravo",
		d,
		"charlie.json",
	)
	assert.NoError(t, e)
	assert.String(t, "Charlie", p.Name)
	assert.Integer(t, 4, s.Count())
	parent := s.Request(2).URL.Query()
	assert.String(t, "1", parent.Get(constant.ConfluenceSpaceIdentifier))
	assert.String(t, "Bravo", parent.Get(constant.ConfluenceTitle))
	assert.String(t, http.MethodPost, s.Last().Method)
	var sent map[string]any
	assert.NoError(t, json.Unmarshal([]byte(s.LastBody()), &sent))
	assert.Any(t, "1", sent["spaceId"])
	assert.Any(t, "5", sent["parentId"])
	assert.Any(t, "Charlie", sent[constant.ConfluenceTitle])
}
