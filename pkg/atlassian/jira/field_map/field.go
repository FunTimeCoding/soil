package field_map

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/field_query"
)

func (m *Map) Field(q *field_query.Query) *jira.Field {
	c := q.Criteria()

	for _, f := range m.fields {
		switch c.Criterion {
		case constant.JiraFieldIdentifierCriterion:
			if f.ID == c.Identifier {
				return f
			}
		case constant.JiraFieldNameCriterion:
			if f.Name == c.Name {
				return f
			}
		default:
			return nil
		}
	}

	return nil
}
