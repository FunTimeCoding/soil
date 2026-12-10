package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/teams/destination"
	"github.com/funtimecoding/soil/pkg/chat/teams/member"
	"github.com/funtimecoding/soil/pkg/chat/teams/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/unit/teams_tester"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/microsoft/graph_server"
	"net/http"
	"testing"
)

func TestTeamsClientAndMockShareFace(t *testing.T) {
	faces := []face.TeamsClient{
		teams_tester.New(t, graph_server.New(t)),
		mock_client.New(t),
	}
	assert.Count(t, 2, faces)
}

func TestJoinedTeamsMapped(t *testing.T) {
	s := graph_server.New(t).Route(
		constant.TeamsPath,
		http.StatusOK,
		`{"value":[{"id":"team-1","displayName":"Kitchen","description":"Lunch planning"}]}`,
	)
	result, e := teams_tester.New(t, s).Teams(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "team-1", result[0].Identifier)
	assert.String(t, "Kitchen", result[0].Name)
	assert.String(t, "Lunch planning", result[0].Description)
}

func TestChannelMessagesKeepUserMessagesOnly(t *testing.T) {
	path := fmt.Sprintf(
		constant.TeamsChannelMessagesPath,
		"team-1",
		"19:channel@thread.tacv2",
	)
	s := graph_server.New(t).Route(
		path,
		http.StatusOK,
		`{"value":[
			{"id":"1","messageType":"message","createdDateTime":"2026-11-23T10:00:00Z","from":{"user":{"displayName":"November"}},"body":{"contentType":"html","content":"<p>lunch at noon?</p><p>at the usual place</p>"},
			 "replies":[
				{"id":"2","messageType":"message","from":{"user":{"displayName":"Juliett"}},"body":{"contentType":"text","content":"yes"}},
				{"id":"3","messageType":"systemEventMessage","body":{"contentType":"html","content":"<systemEventMessage/>"}}
			 ]},
			{"id":"4","messageType":"systemEventMessage","body":{"contentType":"html","content":"<systemEventMessage/>"}},
			{"id":"5","messageType":"message","deletedDateTime":"2026-11-23T11:00:00Z","body":{"contentType":"text","content":""}}
		]}`,
	)
	result, e := teams_tester.New(t, s).ChannelMessages(
		t.Context(),
		"team-1",
		"19:channel@thread.tacv2",
		0,
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "1", result[0].Identifier)
	assert.String(t, "November", result[0].Author)
	assert.String(t, "lunch at noon?\nat the usual place", result[0].Text)
	assert.Integer(t, 1, result[0].Replies)
	x := s.Exchanges(path)
	assert.Count(t, 1, x)
	assert.String(t, "20", x[0].Query.Get("$top"))
	assert.String(t, "replies", x[0].Query.Get("$expand"))
}

func TestChatsNewestFirstWithPageSize(t *testing.T) {
	s := graph_server.New(t).Route(
		constant.TeamsChatsPath,
		http.StatusOK,
		`{"value":[{"id":"19:a@thread.v2","topic":"Book club","chatType":"group","lastUpdatedDateTime":"2026-11-23T10:00:00Z"},{"id":"19:b@thread.v2","chatType":"oneOnOne"}]}`,
	)
	result, e := teams_tester.New(t, s).Chats(t.Context(), 1)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "Book club", result[0].Topic)
	assert.String(t, "group", result[0].Kind)
	x := s.Exchanges(constant.TeamsChatsPath)
	assert.String(t, "1", x[0].Query.Get("$top"))
	assert.String(
		t,
		"lastMessagePreview/createdDateTime desc",
		x[0].Query.Get("$orderby"),
	)
}

func TestChatMessagesPageSizeCapped(t *testing.T) {
	path := fmt.Sprintf(constant.TeamsChatMessagesPath, "19:a@thread.v2")
	s := graph_server.New(t).Route(
		path,
		http.StatusOK,
		`{"value":[{"id":"7","messageType":"message","from":{"application":{"displayName":"Bot"}},"body":{"contentType":"text","content":"<b>raw</b>"}}]}`,
	)
	result, e := teams_tester.New(t, s).ChatMessages(
		t.Context(),
		"19:a@thread.v2",
		500,
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "Bot", result[0].Author)
	assert.String(t, "<b>raw</b>", result[0].Text)
	x := s.Exchanges(path)
	assert.String(t, "50", x[0].Query.Get("$top"))
	assert.String(t, "createdDateTime desc", x[0].Query.Get("$orderby"))
}

func TestChatMessageSentAsHypertextWithLineBreaks(t *testing.T) {
	path := fmt.Sprintf(constant.TeamsChatMessagesPath, "19:a@thread.v2")
	s := graph_server.New(t).Route(
		path,
		http.StatusCreated,
		`{"id":"9","messageType":"message","from":{"user":{"displayName":"Juliett"}},"body":{"contentType":"html","content":"<p>alfa &lt;b&gt;</p>"}}`,
	)
	result, e := teams_tester.New(t, s).Post(
		t.Context(),
		destination.Chat("19:a@thread.v2"),
		"alfa <b>\nbravo",
		nil,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "9", result.Identifier)
	assert.String(t, "Juliett", result.Author)
	x := s.Exchanges(path)
	assert.Count(t, 1, x)
	assert.String(t, http.MethodPost, x[0].Method)
	assert.String(
		t,
		`{"body":{"contentType":"html","content":"alfa &lt;b&gt;<br>bravo"}}`,
		x[0].Body,
	)
}

func TestChatMembersMapped(t *testing.T) {
	path := fmt.Sprintf(constant.TeamsChatMembersPath, "19:a@thread.v2")
	s := graph_server.New(t).Route(
		path,
		http.StatusOK,
		`{"value":[{"id":"membership-1","displayName":"Juliett","userId":"user-9"}]}`,
	)
	result, e := teams_tester.New(t, s).Members(
		t.Context(),
		destination.Chat("19:a@thread.v2"),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "Juliett", result[0].Name)
	assert.String(t, "user-9", result[0].User)
}

func TestChatMessageTagsMentionedMember(t *testing.T) {
	path := fmt.Sprintf(constant.TeamsChatMessagesPath, "19:a@thread.v2")
	s := graph_server.New(t).Route(
		path,
		http.StatusCreated,
		`{"id":"9","messageType":"message","body":{"contentType":"html","content":"<at id=\"0\">Juliett</at> busy?"}}`,
	)
	_, e := teams_tester.New(t, s).Post(
		t.Context(),
		destination.Chat("19:a@thread.v2"),
		"@Juliett busy?",
		[]*member.Member{member.New("Juliett", "user-9")},
	)
	assert.FatalOnError(t, e)
	assert.String(
		t,
		`{"body":{"contentType":"html","content":"<at id=\"0\">Juliett</at> busy?"},"mentions":[{"id":0,"mentionText":"Juliett","mentioned":{"user":{"id":"user-9","displayName":"Juliett","userIdentityType":"aadUser"}}}]}`,
		s.Exchanges(path)[0].Body,
	)
}

func TestChatMessageWithoutNamedMentionInvalid(t *testing.T) {
	s := graph_server.New(t)
	_, e := teams_tester.New(t, s).Post(
		t.Context(),
		destination.Chat("19:a@thread.v2"),
		"busy?",
		[]*member.Member{member.New("Juliett", "user-9")},
	)
	assert.True(t, validation.Is(e))
	assert.Count(
		t,
		0,
		s.Exchanges(
			fmt.Sprintf(constant.TeamsChatMessagesPath, "19:a@thread.v2"),
		),
	)
}

func TestChannelPostGoesToChannelMessages(t *testing.T) {
	path := fmt.Sprintf(
		constant.TeamsChannelMessagesPath,
		"team-1",
		"19:channel@thread.tacv2",
	)
	s := graph_server.New(t).Route(
		path,
		http.StatusCreated,
		`{"id":"10","messageType":"message","body":{"contentType":"html","content":"status"}}`,
	)
	result, e := teams_tester.New(t, s).Post(
		t.Context(),
		destination.Channel("team-1", "19:channel@thread.tacv2"),
		"status",
		nil,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "10", result.Identifier)
	assert.Count(t, 1, s.Exchanges(path))
	assert.String(t, http.MethodPost, s.Exchanges(path)[0].Method)
}

func TestThreadReplyGoesToReplies(t *testing.T) {
	path := fmt.Sprintf(
		constant.TeamsRepliesPath,
		"team-1",
		"19:channel@thread.tacv2",
		"100",
	)
	s := graph_server.New(t).Route(
		path,
		http.StatusCreated,
		`{"id":"11","messageType":"message","body":{"contentType":"html","content":"done"}}`,
	)
	result, e := teams_tester.New(t, s).Post(
		t.Context(),
		destination.Thread("team-1", "19:channel@thread.tacv2", "100"),
		"done",
		nil,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "11", result.Identifier)
	assert.Count(t, 1, s.Exchanges(path))
}

func TestThreadMembersAreChannelMembers(t *testing.T) {
	path := fmt.Sprintf(
		constant.TeamsChannelMembersPath,
		"team-1",
		"19:channel@thread.tacv2",
	)
	s := graph_server.New(t).Route(
		path,
		http.StatusOK,
		`{"value":[{"id":"membership-2","displayName":"Kilo","userId":"user-7"}]}`,
	)
	result, e := teams_tester.New(t, s).Members(
		t.Context(),
		destination.Thread("team-1", "19:channel@thread.tacv2", "100"),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "user-7", result[0].User)
}

func TestUsersSearchedByStartOfNameOrMail(t *testing.T) {
	s := graph_server.New(t).Route(
		constant.TeamsUsersPath,
		http.StatusOK,
		`{"value":[{"id":"user-9","displayName":"O'Brien","mail":"obrien@example.com","userPrincipalName":"obrien@example.com","jobTitle":"Cook"}]}`,
	)
	result, e := teams_tester.New(t, s).Users(t.Context(), "o'b", 5)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "user-9", result[0].Identifier)
	assert.String(t, "O'Brien", result[0].Name)
	assert.String(t, "obrien@example.com", result[0].Mail)
	assert.String(t, "Cook", result[0].Title)
	x := s.Exchanges(constant.TeamsUsersPath)
	assert.Count(t, 1, x)
	assert.String(
		t,
		"startswith(displayName,'o''b') or startswith(mail,'o''b') or startswith(userPrincipalName,'o''b')",
		x[0].Query.Get("$filter"),
	)
	assert.String(t, "5", x[0].Query.Get("$top"))
}

func TestUserReadByMail(t *testing.T) {
	path := fmt.Sprintf(constant.TeamsUserPath, "juliett@example.com")
	s := graph_server.New(t).Route(
		path,
		http.StatusOK,
		`{"id":"user-9","displayName":"Juliett","mail":"juliett@example.com"}`,
	)
	result, e := teams_tester.New(t, s).User(t.Context(), "juliett@example.com")
	assert.FatalOnError(t, e)
	assert.String(t, "user-9", result.Identifier)
	assert.String(t, "Juliett", result.Name)
}

func TestMeMapped(t *testing.T) {
	s := graph_server.New(t).Route(
		"/v1.0/me",
		http.StatusOK,
		`{"id":"me-1","displayName":"Alfa","mail":"alfa@example.com"}`,
	)
	result, e := teams_tester.New(t, s).Me(t.Context())
	assert.FatalOnError(t, e)
	assert.String(t, "me-1", result.Identifier)
	assert.String(t, "Alfa", result.Name)
}

func TestDirectChatCreatedWithBothMembers(t *testing.T) {
	s := graph_server.New(t).Route(
		constant.TeamsCreateChatPath,
		http.StatusCreated,
		`{"id":"19:new@thread.v2","chatType":"oneOnOne"}`,
	)
	result, e := teams_tester.New(t, s).CreateChat(
		t.Context(),
		constant.TeamsDirectChat,
		[]string{"me-1", "user-9"},
		"",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "19:new@thread.v2", result.Identifier)
	assert.String(t, "oneOnOne", result.Kind)
	x := s.Exchanges(constant.TeamsCreateChatPath)
	assert.Count(t, 1, x)
	assert.String(t, http.MethodPost, x[0].Method)
	assert.String(
		t,
		`{"chatType":"oneOnOne","members":[{"@odata.type":"#microsoft.graph.aadUserConversationMember","roles":["owner"],"user@odata.bind":"https://graph.microsoft.com/v1.0/users('me-1')"},{"@odata.type":"#microsoft.graph.aadUserConversationMember","roles":["owner"],"user@odata.bind":"https://graph.microsoft.com/v1.0/users('user-9')"}]}`,
		x[0].Body,
	)
}

func TestChannelsAndRepliesMapped(t *testing.T) {
	s := graph_server.New(t).
		Route(
			fmt.Sprintf(constant.TeamsChannelsPath, "team-1"),
			http.StatusOK,
			`{"value":[{"id":"19:c@thread.tacv2","displayName":"General","membershipType":"standard","webUrl":"https://teams.example/c"}]}`,
		).
		Route(
			fmt.Sprintf(
				constant.TeamsRepliesPath,
				"team-1",
				"19:c@thread.tacv2",
				"100",
			),
			http.StatusOK,
			`{"value":[{"id":"101","messageType":"message","from":{"user":{"displayName":"Kilo"}},"body":{"contentType":"text","content":"ok"}}]}`,
		)
	c := teams_tester.New(t, s)
	channels, e := c.Channels(t.Context(), "team-1")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, channels)
	assert.String(t, "General", channels[0].Name)
	assert.String(t, "standard", channels[0].Membership)
	assert.String(t, "https://teams.example/c", channels[0].Link)
	replies, f := c.Replies(
		t.Context(),
		"team-1",
		"19:c@thread.tacv2",
		"100",
		0,
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, replies)
	assert.String(t, "Kilo", replies[0].Author)
}
