package face

import "context"

type JiraClient interface {
	JiraIssueClient
	JiraSearchClient
	JiraBoardClient
	JiraServiceDeskClient
	JiraMetadataClient
	JiraCommentClient
	JiraProjectClient
	Close()
	Reachable(x context.Context) error
}
