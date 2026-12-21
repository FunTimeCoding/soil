package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/teams/channel"
	"github.com/funtimecoding/soil/pkg/chat/teams/chat"
	"github.com/funtimecoding/soil/pkg/chat/teams/member"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/chat/teams/team"
	"github.com/funtimecoding/soil/pkg/chat/teams/user"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	microsoftConstant "github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/funtimecoding/soil/pkg/tool/gographd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gographd/unit/base"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestChatMessageToolAnswersSentMessage(t *testing.T) {
	s := base.New(t)
	s.Source.AddChat(chat.New("19:alpha@thread.v2", "group"))
	s.Source.AddChatMember(
		"19:alpha@thread.v2",
		member.New("Juliett", "user-9"),
	)
	assert.StringContains(
		t,
		`"text": "@Juliett on it"`,
		s.Tools().MustCallTool(
			constant.SendChatMessage,
			map[string]any{
				"chat":    "19:alpha@thread.v2",
				"text":    "@Juliett on it",
				"mention": []string{"Juliett"},
			},
		),
	)
	assert.Count(t, 1, s.Source.Mentioned)
}

func TestDirectMessageToolOpensChatAndSends(t *testing.T) {
	s := base.New(t)
	s.Source.SetMe(user.New("me-1", "Alfa", "alfa@example.com"))
	s.Source.AddUser(user.New("user-7", "Kilo", "kilo@example.com"))
	assert.StringContains(
		t,
		`"text": "hi"`,
		s.Tools().MustCallTool(
			constant.SendDirectMessage,
			map[string]any{"user": "Kilo", "text": "hi"},
		),
	)
	chats, e := s.Source.Chats(t.Context(), 0)
	assert.NoError(t, e)
	assert.Count(t, 1, chats)
}

func TestThreadReplyToolAnswersSentMessage(t *testing.T) {
	s := base.New(t)
	s.Source.AddTeam(team.New("team-1", "Kitchen"))
	s.Source.AddChannel("team-1", channel.New("channel-2", "Lunch"))
	s.Source.AddMessage(
		"team-1",
		"channel-2",
		message.New("100", "November", "lunch at noon?"),
	)
	assert.StringContains(
		t,
		`"text": "done"`,
		s.Tools().MustCallTool(
			constant.ReplyToThread,
			map[string]any{
				"team":    "Kitchen",
				"channel": "Lunch",
				"message": "100",
				"text":    "done",
			},
		),
	)
}

func TestUnknownTeamAnsweredQuietly(t *testing.T) {
	s := base.New(t)
	assert.String(
		t,
		"team not found: Finance",
		s.Tools().MustCallToolError(
			constant.ListChannels,
			map[string]any{"team": "Finance"},
		),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestMissingSignInAnsweredAndCaptured(t *testing.T) {
	s := base.New(t)
	s.Source.Failure = not_configured.Format(
		microsoftConstant.AuthenticationMissing,
	)
	assert.StringContains(
		t,
		"graph authentication required: run gograph login",
		s.Tools().MustCallToolError(constant.ListTeams, map[string]any{}),
	)
	assert.Count(t, 1, s.Reporter.Events())
}

func TestUnclassifiedFailureCaptured(t *testing.T) {
	s := base.New(t)
	s.Source.Failure = errors.New("graph answered nonsense")
	s.Tools().MustCallToolError(constant.MyChats, map[string]any{})
	assert.Count(t, 1, s.Reporter.Events())
}

func TestOutageAnsweredWithoutCapture(t *testing.T) {
	s := base.New(t)
	s.Source.Failure = outage_tester.RefusedDial()
	c := s.Tools()

	for range 2 {
		c.MustCallToolError(constant.ListTeams, map[string]any{})
	}

	assert.Count(t, 0, s.Reporter.Events())
}
