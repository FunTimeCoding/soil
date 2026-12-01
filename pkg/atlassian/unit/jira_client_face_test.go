package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/face"
	"github.com/funtimecoding/soil/pkg/atlassian/jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/mock_client"
	"testing"
)

func TestJiraClientAndItsMockShareFace(t *testing.T) {
	var c *jira.Client
	m := mock_client.New(t)
	faces := []face.JiraClient{c, m}
	assert.Count(t, 2, faces)
}
