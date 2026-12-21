package unit

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/unit/service_tester"
	"net/http"
	"net/url"
	"testing"
)

func TestChannelPageShowsMessages(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.AddChannel(1, 2, "general")
	o.Discord.AddMessage(2, 3, "hello there")
	body := o.Served().Body(t, "/guilds/1/channels/2")
	assert.StringContains(t, "hello there", body)
	assert.StringContains(t, "# general", body)
	assert.StringContains(
		t,
		`href="/guilds/1/channels/2" aria-current="true"`,
		body,
	)
	assert.StringContains(t, `action="/guilds/1/channels/2/messages"`, body)
}

func TestGuildPageWithoutChannelShowsPlaceholder(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.AddChannel(1, 2, "general")
	body := o.Served().Body(t, "/guilds/1")
	assert.StringContains(t, "Select a channel", body)
	assert.StringContains(t, `title="Alfa Guild" aria-current="true">AG<`, body)
}

func TestRootRedirectsToFirstGuild(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.AddChannel(1, 2, "general")
	assert.StringContains(
		t,
		`href="/guilds/1/channels/2"`,
		o.Served().Body(t, "/"),
	)
}

func TestPostMessageFromPage(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.AddChannel(1, 2, "general")
	body := o.Served().PostBody(
		t,
		"/guilds/1/channels/2/messages",
		url.Values{"message": {"from the page"}},
	)
	assert.StringContains(t, "from the page", body)
	assert.Count(t, 1, o.Discord.MustRecentMessages(t.Context(), 2, 10))
}

func TestBlankMessageNotPosted(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.AddChannel(1, 2, "general")
	o.Served().PostBody(
		t,
		"/guilds/1/channels/2/messages",
		url.Values{"message": {"   "}},
	)
	assert.Count(t, 0, o.Discord.MustRecentMessages(t.Context(), 2, 10))
}

func TestAnimatedImagesServedStill(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.SetIcon(1, "a_bravo")
	o.Discord.AddChannel(1, 2, "general")
	o.Discord.AddMessage(2, 3, "hello there")
	o.Discord.SetAvatar(2, 3, 4, "a_charlie")
	body := o.Served().Body(t, "/guilds/1/channels/2")
	assert.StringContains(
		t,
		"https://cdn.discordapp.com/icons/1/a_bravo.png?size=96",
		body,
	)
	assert.StringContains(
		t,
		"https://cdn.discordapp.com/avatars/4/a_charlie.png?size=80",
		body,
	)
	assert.StringNotContains(t, ".gif", body)
}

func TestCategoryHeadsItsChannels(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddGuild(1, "Alfa Guild")
	o.Discord.AddCategory(1, 10, "Text Channels")
	o.Discord.AddChildChannel(
		1,
		10,
		11,
		"general",
		discord.ChannelTypeGuildText,
	)
	o.Discord.AddCategory(1, 20, "Voice Channels")
	o.Discord.AddChildChannel(
		1,
		20,
		21,
		"lounge",
		discord.ChannelTypeGuildVoice,
	)
	body := o.Served().Body(t, "/guilds/1")
	assert.StringContains(
		t,
		`Text Channels</div><a class="channel-link" href="/guilds/1/channels/11">general</a>`,
		body,
	)
	assert.StringNotContains(t, "Voice Channels", body)
	assert.StringNotContains(t, "lounge", body)
}

func TestMalformedGuildAddressNotFound(t *testing.T) {
	o := service_tester.New(t)
	assert.Integer(t, http.StatusNotFound, o.Served().Status(t, "/guilds/alfa"))
	assert.Count(t, 0, o.Reporter.Events())
}
