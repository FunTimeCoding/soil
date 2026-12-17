package unit

import (
	"errors"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/unit/grant_tester"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"testing"
	"time"
)

func TestGrantAsksForLitToggle(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)
	reason, asks := r.Check(
		"git add a.go && git commit -m change && git push origin main",
	)
	assert.String(t, "", reason)
	assert.Strings(
		t,
		[]string{
			"git commit writes history; the git-write toggle on this session's card lets it ask",
			"git push writes history; the git-write toggle on this session's card lets it ask",
		},
		asks,
	)
}

func TestGrantAsksInAnyRepository(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)

	for _, command := range []string{
		"cd /elsewhere && git commit -m change",
		"git -C /elsewhere commit -m change",
		`git -C "$target" commit -m change`,
		"GIT_DIR=/elsewhere git commit -m change",
		"git --git-dir /elsewhere commit -m change",
	} {
		reason, asks := r.Check(command)
		assert.String(t, "", reason)
		assert.Count(t, 1, asks)
	}
}

func TestGrantAnswersAskThroughHook(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)
	other := "other-session"
	r.Mock.Join(other, 1, time.Now())
	output, _, code := r.Guard(r.Session, r.Directory, "git commit -m change")
	assert.Integer(t, 0, code)
	assert.StringContains(t, `"permissionDecision":"ask"`, output)
	assert.StringContains(
		t,
		"the git-write toggle on this session's card lets it ask",
		output,
	)
	_, failure, code := r.Guard(other, r.Directory, "git commit -m change")
	assert.Integer(t, 2, code)
	assert.StringContains(
		t,
		"git commit writes history - committing and publishing belong to the user; leave it to them",
		failure,
	)
}

func TestGrantRefusesWithoutToggle(t *testing.T) {
	r := grant_tester.New(t)
	r.Light("curl")
	reason, _ := r.Check("git push origin main")
	assert.String(
		t,
		"git push writes history - committing and publishing belong to the user; leave it to them",
		reason,
	)
}

func TestGrantRefusesWritersOutsideSet(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)

	for _, s := range []string{"tag", "merge", "rebase", "cherry-pick"} {
		reason, _ := r.Check(fmt.Sprintf("git %s main", s))
		assert.String(
			t,
			fmt.Sprintf(
				"git %s writes history - committing and publishing belong to the user; leave it to them",
				s,
			),
			reason,
		)
	}
}

func TestGrantRefusesDangerousPush(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)

	for _, command := range []string{
		"git push --force origin main",
		"git push -f origin main",
		"git push -uf origin main",
		"git push --force-with-lease=main origin main",
		"git push origin +main",
		"git push origin :main",
		"git push --tags origin",
		"git push --follow-tags origin main",
		"git push --delete origin main",
		"git push --mirror origin",
		"git push --all origin",
		"git push --repo=elsewhere",
		"git push https://example.com/other.git main",
		"git push ../other main",
	} {
		reason, _ := r.Check(command)
		assert.String(
			t,
			"git push writes history - committing and publishing belong to the user; leave it to them",
			reason,
		)
	}
}

func TestGrantRefusesUnreadableCall(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)

	for _, command := range []string{
		`git commit -m change "$file"`,
		"bash -c 'git commit -m change'",
		"git commit -m change && bash -c 'if (( then'",
	} {
		reason, _ := r.Check(command)
		assert.String(
			t,
			"git commit writes history - committing and publishing belong to the user; leave it to them",
			reason,
		)
	}
}

func TestGrantOfInterruptedHookNeverReadsLabel(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)
	reason, asks := r.CheckCancelled("git commit -m change")
	assert.String(
		t,
		"git commit writes history, and the allow label could not be read from goclauded (context canceled) - leave it to the user",
		reason,
	)
	assert.Count(t, 0, asks)
}

func TestGrantRefusesWhenDaemonUnreachable(t *testing.T) {
	r := grant_tester.New(t)
	r.Light(goclaudedConstant.GitWriteToggle)
	r.Mock.Fail(errors.New("connection refused"))
	reason, _ := r.Check("git commit -m change")
	assert.String(
		t,
		"git commit writes history, and the allow label could not be read from goclauded (connection refused) - leave it to the user",
		reason,
	)
}

func TestGitDirectoryOptionValueSkipped(t *testing.T) {
	assert.String(
		t,
		"git commit writes history - committing and publishing belong to the user; leave it to them",
		guard.BlockReason("darwin", "git --git-dir /elsewhere commit -m change"),
	)
}
