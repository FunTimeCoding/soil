package unit

import (
	"encoding/json"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/unit/atlassian_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestCreateIssueSendsFieldsAndReadsItBack(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusCreated, http.StatusOK),
		upstream_server.WithAnswer(
			`{"id":"10","key":"ALFA-7"}`,
			`[]`,
			`{"id":"10","key":"ALFA-7","fields":{"summary":"Alfa"}}`,
		),
	)
	i, e := atlassian_tester.New(t).JiraClient(s.URL).CreateNative(
		t.Context(),
		&jira.Issue{
			Fields: &jira.IssueFields{
				Summary: "Alfa",
				Type:    jira.IssueType{Name: "Task"},
				Project: jira.Project{Key: "ALFA"},
			},
		},
	)
	assert.NoError(t, e)
	assert.String(t, "ALFA-7", i.Key)
	assert.Integer(t, 3, s.Count())
	assert.String(t, http.MethodPost, s.Request(0).Method)
	assert.String(t, "/rest/api/2/issue", s.Request(0).URL.Path)
	var sent jira.Issue
	assert.NoError(t, json.Unmarshal([]byte(s.Body(0)), &sent))
	assert.String(t, "Alfa", sent.Fields.Summary)
	assert.String(t, "Task", sent.Fields.Type.Name)
	assert.String(t, "ALFA", sent.Fields.Project.Key)
	assert.String(t, "/rest/api/2/issue/ALFA-7", s.Last().URL.Path)
}

func TestDeleteIssueSendsDelete(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	assert.NoError(
		t,
		atlassian_tester.New(t).JiraClient(s.URL).DeleteIssue(
			t.Context(),
			"ALFA-7",
		),
	)
	assert.String(t, http.MethodDelete, s.Last().Method)
	assert.String(t, "/rest/api/2/issue/ALFA-7", s.Last().URL.Path)
}
