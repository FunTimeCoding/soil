package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"goatlassian",
	"Jira and Confluence management CLI",
	"goatlassian <jira|confluence> <command>",
)

const (
	JiraUsage       = "jira"
	ConfluenceUsage = "confluence"
)
