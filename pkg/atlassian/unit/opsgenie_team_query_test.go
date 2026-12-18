package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team_map"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/types/team_query"
	"testing"
)

func TestTeamMapReadsByIdentifierAndName(t *testing.T) {
	m := team_map.New(nil)
	m.Add("alfa", "Bravo", "")
	m.AddKey("Bravo", "B")
	assert.String(t, "Bravo", m.Team(team_query.New().Identifier("alfa")).Name)
	assert.String(t, "alfa", m.Team(team_query.New().Name("Bravo")).Identifier)
	assert.String(t, "B", m.Key(team_query.New().Identifier("alfa")))
	assert.String(t, "B", m.Key(team_query.New().Name("Bravo")))
	assert.String(t, "no key", m.Key(team_query.New().Name("Charlie")))
	assert.Nil(t, m.Team(team_query.New()))
}
