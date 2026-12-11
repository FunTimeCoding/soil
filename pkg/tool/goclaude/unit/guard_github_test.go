package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard"
	"testing"
)

func TestGitHubReadNeedsNoApproval(t *testing.T) {
	assert.String(t, "", guard.AskReason("gh api repos/alfa/bravo/releases"))
	assert.String(
		t,
		"",
		guard.AskReason(`gh api "repos/$o/bravo/issues/7/comments" --paginate`),
	)
	assert.String(t, "", guard.AskReason("gh api repos/alfa/bravo --jq .name"))
	assert.String(
		t,
		"",
		guard.AskReason("gh api -H 'Accept: x' repos/alfa/bravo"),
	)
	assert.String(t, "", guard.AskReason("gh run list -R alfa/bravo -L 5"))
	assert.String(t, "", guard.AskReason("gh pr view 7 --json title"))
	assert.String(t, "", guard.AskReason("gh release create v1 -F notes.md"))
}

func TestGitHubWritingOptionNeedsApproval(t *testing.T) {
	assert.String(
		t,
		"gh api -X can send a request that writes",
		guard.AskReason("gh api -X DELETE repos/alfa/bravo"),
	)
	assert.String(
		t,
		"gh api --method=PATCH can send a request that writes",
		guard.AskReason("gh api --method=PATCH repos/alfa/bravo"),
	)
	assert.String(
		t,
		"gh api -XPOST can send a request that writes",
		guard.AskReason("gh api -XPOST repos/alfa/bravo/issues"),
	)
	assert.String(
		t,
		"gh api -f can send a request that writes",
		guard.AskReason("gh api repos/alfa/bravo/issues -f title=charlie"),
	)
	assert.String(
		t,
		"gh api -Fbody=@x can send a request that writes",
		guard.AskReason("gh api repos/alfa/bravo/issues -Fbody=@x"),
	)
	assert.String(
		t,
		"gh api --raw-field can send a request that writes",
		guard.AskReason("gh api repos/alfa/bravo --raw-field name=delta"),
	)
	assert.String(
		t,
		"gh api --input can send a request that writes",
		guard.AskReason("timeout 9 gh api repos/alfa/bravo --input body.json"),
	)
}

func TestGitHubGraphNeedsApproval(t *testing.T) {
	assert.String(
		t,
		"gh api graphql can run a mutation",
		guard.AskReason("gh api graphql --paginate"),
	)
}

func TestUnreadableGitHubArgumentsNeedApproval(t *testing.T) {
	reason := "gh api with an argument from an expansion or xargs input could send a request that writes"

	for _, command := range []string{
		"gh api $path",
		`gh api repos/alfa/bravo "$flag"`,
		"echo repos/alfa/bravo | xargs gh api",
		"gh api repos/alfa/bravo && (",
	} {
		assert.String(t, reason, guard.AskReason(command))
	}
}
