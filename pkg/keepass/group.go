package keepass

import (
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/keepass/constant"
	"github.com/funtimecoding/soil/pkg/keepass/types/group_query"
	"github.com/tobischo/gokeepasslib/v3"
)

func (c *Client) Group(q *group_query.Query) (*gokeepasslib.Group, error) {
	s := q.Criteria()

	switch s.Criterion {
	case constant.GroupPathCriterion:
		return c.resolvePath(s.Path), nil
	case constant.GroupNameCriterion:
		found := namedGroups(c.database.Content.Root.Groups, s.Name)

		switch len(found) {
		case 0:
			return nil, nil
		case 1:
			return found[0], nil
		default:
			return nil, ambiguous.Format(constant.GroupAmbiguous, s.Name)
		}
	default:
		return nil, validation.New(constant.GroupQueryUnset)
	}
}
