package mock_client

import "github.com/funtimecoding/soil/pkg/service_concern/concern_report"

func New() *Client {
	return &Client{reports: map[string]*concern_report.Report{}}
}
