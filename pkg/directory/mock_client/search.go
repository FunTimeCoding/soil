package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/types/search_record"
	"maps"
	"slices"
	"strings"
)

func (c *Client) Search(
	_ context.Context,
	filter string,
	_ []string,
) ([]*search_record.Record, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	class := strings.TrimSuffix(
		strings.TrimPrefix(filter, "(objectClass="),
		")",
	)
	var result []*search_record.Record

	for _, name := range c.order {
		attributes := c.records[name]

		if slices.Contains(attributes[constant.ClassAttribute], class) {
			result = append(
				result,
				search_record.New(name, maps.Clone(attributes)),
			)
		}
	}

	return result, nil
}
