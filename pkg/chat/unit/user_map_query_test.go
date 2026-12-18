package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/user_map"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/mattermost/mattermost/server/public/model"
	"testing"
)

func TestUserMapReadsByIdentifierAndUsername(t *testing.T) {
	m := user_map.New(
		func(s string) string {
			return join.Empty(s, "-alias")
		},
		[]string{},
	)
	m.Add(&model.User{Id: "alfa", Username: "bravo"})
	assert.String(
		t,
		"bravo",
		m.User(user_query.New().Identifier("alfa")).Username,
	)
	assert.String(t, "alfa", m.User(user_query.New().Name("bravo")).Id)
	assert.Nil(t, m.User(user_query.New().Name("bravo-alias")))
	assert.Nil(t, m.User(user_query.New()))
	assert.String(t, "bravo", m.Username("bravo-alias"))
	assert.String(t, "@bravo", m.Mention("bravo"))
	assert.Integer(t, 1, m.Count())
}
