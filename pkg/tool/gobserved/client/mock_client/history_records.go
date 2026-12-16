package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"slices"
)

func (c *Client) historyRecords(
	p *client.GetHistoryParams,
) ([]client.HistoryRecord, error) {
	selectors := 0

	for _, given := range []bool{
		p.Name != nil,
		p.After != nil,
		p.Identifier != nil,
	} {
		if given {
			selectors++
		}
	}

	if selectors != 1 {
		return nil, validation.New(constant.HistorySelector)
	}

	result := []client.HistoryRecord{}

	switch {
	case p.Name != nil:
		for _, r := range slices.Backward(c.records) {
			if r.Name == *p.Name {
				result = append(result, r)
			}
		}
	case p.After != nil:
		limit := reader.Page(p.Limit)

		for _, r := range c.records {
			if r.Identifier > *p.After && len(result) < limit {
				result = append(result, r)
			}
		}
	default:
		wanted := reader.Identifiers(*p.Identifier)

		for _, r := range c.records {
			if slices.Contains(wanted, uint(r.Identifier)) {
				result = append(result, r)
			}
		}
	}

	return result, nil
}
