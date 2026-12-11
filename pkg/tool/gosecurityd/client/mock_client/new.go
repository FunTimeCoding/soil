package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/client"
	"time"
)

func New() *Client {
	result := &Client{
		vulnerabilities: map[string]*client.Vulnerability{},
		statuses:        map[string]*client.DebianStatus{},
		snapshots:       map[string]client.SystemSnapshot{},
		updated:         map[string]time.Time{},
		details:         map[string]*client.SystemDetail{},
		affected:        map[string]*client.AffectedSystems{},
	}

	return result
}
