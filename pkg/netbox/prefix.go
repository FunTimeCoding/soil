package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/netbox/types/prefix_query"
)

func (c *Client) Prefix(
	x context.Context,
	q *prefix_query.Query,
) (*prefix.Prefix, error) {
	s := q.Criteria()
	var value string

	switch s.Criterion {
	case constant.PrefixNetworkCriterion:
		value = s.Network
	case constant.PrefixDescriptionCriterion:
		value = s.Description
	default:
		return nil, validation.New(constant.PrefixQueryUnset)
	}

	all, e := c.Prefixes(x)

	if e != nil {
		return nil, e
	}

	var result []*prefix.Prefix

	for _, p := range all {
		held := p.Description

		if s.Criterion == constant.PrefixNetworkCriterion {
			held = p.Network
		}

		if held == value {
			result = append(result, p)
		}
	}

	switch len(result) {
	case 0:
		return nil, not_found.New(constant.PrefixKind, value)
	case 1:
		return result[0], nil
	default:
		return nil, ambiguous.Format(
			constant.PrefixAmbiguous,
			value,
			len(result),
		)
	}
}
