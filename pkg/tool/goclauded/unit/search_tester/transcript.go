package search_tester

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func Transcript() string {
	return join.Empty(
		Line(
			"u1",
			generativeConstant.RoleUser,
			"2026-10-07T20:00:00Z",
			false,
			`"how does the legacy protocol pin work"`,
		),
		Line(
			"a1",
			generativeConstant.RoleAssistant,
			"2026-10-07T20:01:00Z",
			false,
			`[{"type":"text","text":"advertise legacy versions through the discover RPC"}]`,
		),
		Line(
			"a2",
			generativeConstant.RoleAssistant,
			"2026-10-07T20:02:00Z",
			false,
			`[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"/tmp/setup.go","old_string":"heartbeat","new_string":"WithStreamableHTTPProtocolVersions"}}]`,
		),
		Line(
			"a3",
			generativeConstant.RoleAssistant,
			"2026-10-07T20:03:00Z",
			false,
			`[{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"go test ./...","description":"run the tests"}}]`,
		),
		Line(
			"r1",
			generativeConstant.RoleUser,
			"2026-10-07T20:04:00Z",
			false,
			`[{"type":"tool_result","tool_use_id":"t2","content":"PASS legacy suite"}]`,
		),
		Line(
			"m1",
			generativeConstant.RoleUser,
			"2026-10-07T20:05:00Z",
			false,
			`"<command-name>/clear</command-name>"`,
		),
		Line(
			"m2",
			generativeConstant.RoleUser,
			"2026-10-07T20:06:00Z",
			true,
			`"Caveat: hidden meta line"`,
		),
	)
}
