package unit

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/field_query"
	"testing"
)

func TestFieldMapReadsByIdentifierAndName(t *testing.T) {
	m := field_map.New(
		[]jira.Field{
			{ID: "customfield_1", Name: "Alfa"},
			{ID: "customfield_2", Name: "Bravo"},
		},
	)
	assert.String(
		t,
		"Bravo",
		m.Field(field_query.New().Identifier("customfield_2")).Name,
	)
	assert.String(
		t,
		"customfield_1",
		m.Field(field_query.New().Name("Alfa")).ID,
	)
	assert.Nil(t, m.Field(field_query.New().Name("Charlie")))
	assert.Nil(t, m.Field(field_query.New()))
	assert.String(t, "Bravo", m.Name("customfield_2"))
}
