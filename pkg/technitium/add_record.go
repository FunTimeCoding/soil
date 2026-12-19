package technitium

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/technitium/record"
	"github.com/funtimecoding/soil/pkg/technitium/response"
	"net/url"
)

func (c *Client) AddRecord(
	x context.Context,
	domain string,
	recordType string,
	value string,
) (*record.Record, error) {
	var result response.AddRecord
	path := fmt.Sprintf(
		"/zones/records/add?domain=%s&type=%s",
		url.QueryEscape(domain),
		url.QueryEscape(recordType),
	)

	switch recordType {
	case "A", "AAAA":
		path = fmt.Sprintf("%s&ipAddress=%s", path, url.QueryEscape(value))
	case "CNAME":
		path = fmt.Sprintf("%s&cname=%s", path, url.QueryEscape(value))
	case "PTR":
		path = fmt.Sprintf("%s&ptrName=%s", path, url.QueryEscape(value))
	case "TXT":
		path = fmt.Sprintf("%s&text=%s", path, url.QueryEscape(value))
	}

	return result.AddedRecord, c.get(x, path, &result)
}
