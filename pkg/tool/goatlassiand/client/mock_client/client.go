package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
)

type Client struct {
	Found    []*client.JiraIssue
	Projects []*client.JiraProject
	Failure  error
	Searches int
	Closed   int
	failures *failure.Failure
}
