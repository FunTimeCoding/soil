package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/client"
	"slices"
)

func (c *Client) alertRecords(
	p *client.GetAlertsParams,
) ([]client.AlertsResponse, error) {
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
		return nil, validation.New(constant.AlertSelector)
	}

	result := []client.AlertsResponse{}

	switch {
	case p.Name != nil:
		for _, a := range slices.Backward(c.alerts) {
			if a.Name == *p.Name {
				result = append(result, a)
			}
		}
	case p.After != nil:
		limit := constant.PageDefault

		if p.Limit != nil {
			limit = min(max(*p.Limit, 1), constant.PageMaximum)
		}

		for _, a := range c.alerts {
			if a.Identifier > *p.After && len(result) < limit {
				result = append(result, a)
			}
		}
	default:
		var wanted []int

		for _, i := range *p.Identifier {
			if i > 0 && len(wanted) < constant.PageMaximum {
				wanted = append(wanted, i)
			}
		}

		for _, a := range c.alerts {
			if slices.Contains(wanted, a.Identifier) {
				result = append(result, a)
			}
		}
	}

	return result, nil
}
