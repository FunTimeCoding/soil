package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func (c *Client) SeedHistory(
	instance string,
	name string,
	labels map[string]string,
	start time.Time,
) client.HistoryRecord {
	c.identifier++
	result := client.HistoryRecord{
		Identifier:  c.identifier,
		Instance:    instance,
		Fingerprint: name,
		Name:        name,
		Labels:      labels,
		Start:       start.Format(time.RFC3339),
		Status:      client.Firing,
	}
	c.records = append(c.records, result)

	return result
}
