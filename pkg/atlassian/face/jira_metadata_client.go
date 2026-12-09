package face

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/custom_field_value"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/link_type"
)

type JiraMetadataClient interface {
	CreateMeta(
		x context.Context,
		key string,
	) (*jira.CreateMetaInfo, error)
	MetaProject(
		x context.Context,
		key string,
	) (*jira.MetaProject, error)
	MetaIssueType(
		p *jira.MetaProject,
		issueType string,
	) (*jira.MetaIssueType, error)
	IssueTypeFields(t *jira.MetaIssueType) (map[string]string, error)
	Fields(x context.Context) ([]jira.Field, error)
	FieldMap(x context.Context) (*field_map.Map, error)
	MustFieldMap(x context.Context) *field_map.Map
	CustomFieldValues(
		x context.Context,
		key string,
		issueType string,
		fieldName string,
	) ([]custom_field_value.Value, error)
	MustCustomFieldValues(
		x context.Context,
		key string,
		issueType string,
		fieldName string,
	) []custom_field_value.Value
	LinkTypes(x context.Context) ([]link_type.Type, error)
	DefaultProjectKey() string
}
