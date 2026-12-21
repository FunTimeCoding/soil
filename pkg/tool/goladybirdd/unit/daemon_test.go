package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/time/wait_tester"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/whitelist_tester"
	"go.uber.org/goleak"
	"strings"
	"testing"
	"time"
)

func TestDaemonLeavesNothingRunning(t *testing.T) {
	s := base.New(t)
	before := goleak.IgnoreCurrent()
	s.Daemon().Close()
	goleak.VerifyNone(t, before)
}

func TestDaemonWithoutCredentialInstallsNothing(t *testing.T) {
	s := base.New(t)
	s.Daemon()
	assert.Count(t, 0, s.Client.Preloads())
}

func TestDaemonWithCredentialInstallsPreload(t *testing.T) {
	s := base.New(t, base.WithCredential())
	s.Daemon()
	preloads := s.Client.Preloads()
	assert.Count(t, 1, preloads)
	assert.String(t, "credential", preloads[0].Arguments[0].Value.Channel)
	assert.StringContains(t, "const secret = \"", preloads[0].Declaration)
	assert.False(t, strings.Contains(preloads[0].Declaration, "%s"))
}

func TestDaemonCredentialMessageReachesService(t *testing.T) {
	s := base.New(t, base.WithCredential())
	s.Client.AddContext("alfa", "https://gate.example/")
	s.Client.SetResult(
		constant.CredentialReceive,
		`{"type":"string","value":"shown"}`,
	)

	for _, w := range s.Daemon().Workers() {
		w.Start(t.Context())
	}

	s.Client.Emit(s.Message("alfa", `{"kind":"offers"}`))
	wait_tester.Await(
		t,
		func() bool { return len(s.Client.Calls()) == 1 },
		5*time.Second,
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestDaemonWithCredentialLeavesNothingRunning(t *testing.T) {
	s := base.New(t, base.WithCredential())
	before := goleak.IgnoreCurrent()
	d := s.Daemon()

	for _, w := range d.Workers() {
		w.Start(t.Context())
	}

	d.Close()
	goleak.VerifyNone(t, before)
	assert.Integer(t, 1, s.Credential.Closed)
}

func TestDaemonCleansProfileAtStart(t *testing.T) {
	profile := t.TempDir()
	w := whitelist_tester.New(t)
	w.SetProfile(profile)
	w.Cookies(constant.FixtureCookieTable, "tracker.test")
	base.New(t, base.WithProfile(profile)).Daemon()
	assert.Strings(t, []string{}, w.Remaining())
}

func TestDaemonClosesClient(t *testing.T) {
	s := base.New(t)
	s.Daemon().Close()
	assert.True(t, s.Client.Closed())
}

func TestDaemonListsBrowserBeforeItsGuard(t *testing.T) {
	s := base.New(t)
	workers := s.Daemon().Workers()
	assert.True(t, workers[0] == face.Worker(s.Client))
	_, guard := workers[1].(*peer.Guard)
	assert.True(t, guard)
}
