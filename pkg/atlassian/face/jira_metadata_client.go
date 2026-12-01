package face

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/custom_field_value"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/link_type"
)

type JiraMetadataClient interface {
	CreateMeta(key string) (*jira.CreateMetaInfo, error)
	EditMeta(key string) (*jira.EditMetaInfo, error)
	MetaProject(key string) (*jira.MetaProject, error)
	MetaIssueType(
		p *jira.MetaProject,
		issueType string,
	) (*jira.MetaIssueType, error)
	IssueTypeFields(t *jira.MetaIssueType) (map[string]string, error)
	PrintIssueFields(
		projectKey string,
		issueType string,
	)
	Fields() ([]jira.Field, error)
	FieldMap() (*field_map.Map, error)
	MustFieldMap() *field_map.Map
	CustomFieldValues(
		key string,
		issueType string,
		fieldName string,
	) ([]custom_field_value.Value, error)
	MustCustomFieldValues(
		key string,
		issueType string,
		fieldName string,
	) []custom_field_value.Value
	LinkTypes() ([]link_type.Type, error)
	DefaultIssueType() string
	DefaultProjectKey() string
	DefaultProjectName() string
}
