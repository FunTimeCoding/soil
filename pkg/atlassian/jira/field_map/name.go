package field_map

import (
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/field_query"
)

func (m *Map) Name(identifier string) string {
	f := m.Field(field_query.New().Identifier(identifier))

	if f == nil {
		return constant.JiraUnknown
	}

	return f.Name
}
