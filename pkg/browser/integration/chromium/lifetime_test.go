//go:build browser

package chromium

import (
	"context"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/lifetime_tester"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"runtime"
	"testing"
	"time"
)

func TestBodyKeepsTabOpen(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.StringContains(t, "quiet", s.Body(identifier))
	s.AssertTabAlive(identifier)
}

func TestBodyOnStalledPageKeepsTabOpen(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureStalledRoute)
	assert.StringContains(t, "stalled", s.Body(identifier))
	s.AssertTabAlive(identifier)
}

func TestClientCloseAfterAcquireKeepsTabOpen(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.StringContains(t, "quiet", s.Body(identifier))
	s.Client.Close()
	s.AssertTabAlive(identifier)
}

func TestClientCloseAfterAcquireOnBusyPageKeepsTabOpen(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureBusyRoute)
	assert.StringContains(t, "busy", s.Body(identifier))
	s.Client.Close()
	s.AssertTabAlive(identifier)
}

func TestClientCloseDetachesAcquiredContextAndKeepsTab(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	x, f := s.Client.TargetContext(identifier)
	assert.NoError(t, f)
	assert.StringContains(t, "quiet", s.Body(identifier))
	s.Client.Close()
	assert.ErrorIs(t, x.Err(), context.Canceled)
	s.AssertTabAlive(identifier)
}

func TestClientCloseWithoutAcquireKeepsTabOpen(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	fresh := chromium.New("localhost", s.Port)
	fresh.Close()
	s.AssertTabAlive(identifier)
}

func TestDetachCarriesSessionOnly(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	w := lifetime_tester.New(t)
	detached := w.WatchKind(s, constant.ChromiumEventKindDetached)
	x, cancel := chromedp.NewContext(
		s.Client.Context(),
		chromedp.WithTargetID(target.ID(identifier)),
	)
	_, f := chromedp.Run(x, chromedp.OuterHTML(constant.ChromiumBodySelector))
	assert.NoError(t, f)
	cancel()
	e := w.AwaitEvent(detached)
	assert.String(t, "", e.TargetIdentifier)
	assert.True(t, e.SessionIdentifier != "")
}

func TestWatchRecordsTargetDestroyedByAnotherClient(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	w := lifetime_tester.New(t)
	destroyed := w.WatchKind(s, constant.ChromiumEventKindDestroyed)
	other := chromium.New("localhost", s.Port)
	other.Start(t.Context())
	assert.NoError(t, other.CloseTab(t.Context(), identifier))
	w.AwaitTarget(destroyed, identifier)
	other.Close()
}

func TestProtocolReadsBorrowedTab(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.New(t.Context(), s.Client, constant.ChromiumFixtureQuietRoute)
	assert.StringContains(t, "quiet", p.MustBody(t.Context()))
	assert.Integer(t, 1, s.Client.TargetCount())
	s.AssertTabAlive(identifier)
}

func TestProtocolAbsentTabLeavesClientUsable(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.String(
		t,
		"tab not found",
		lifetime_tester.New(t).ProtocolAbsent(s.Client),
	)
	assert.Integer(t, 0, s.Client.TargetCount())
	assert.NotNil(
		t,
		s.Client.MustHostTab(t.Context(), constant.ChromiumFixtureQuietRoute),
	)
	s.AssertTabAlive(identifier)
}

func TestPruneReleasesTargetGoroutines(t *testing.T) {
	s := base.New(t)
	w := lifetime_tester.New(t)
	w.Cycle(s)
	time.Sleep(constant.ChromiumFixtureCloseSettlePeriod)
	before := runtime.NumGoroutine()

	for range constant.ChromiumFixtureSharedCycleCount {
		w.Cycle(s)
	}

	time.Sleep(constant.ChromiumFixtureCloseSettlePeriod)
	runtime.GC()
	after := runtime.NumGoroutine()
	assert.True(t, after-before < constant.ChromiumFixtureSharedCycleCount)
	assert.Integer(t, 0, s.Client.TargetCount())
}

func TestReconnectReleasesAbandonedTargetGoroutines(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.StringContains(t, "quiet", s.Body(identifier))
	time.Sleep(constant.ChromiumFixtureCloseSettlePeriod)
	before := runtime.NumGoroutine()

	for range constant.ChromiumFixtureSharedCycleCount {
		errors.Log(chromedp.Cancel(s.Client.Context()))
		assert.StringContains(t, "quiet", s.Body(identifier))
	}

	time.Sleep(constant.ChromiumFixtureCloseSettlePeriod)
	runtime.GC()
	after := runtime.NumGoroutine()
	assert.True(t, after-before < constant.ChromiumFixtureSharedCycleCount)
	assert.Integer(t, 1, s.Client.TargetCount())
	s.AssertTabAlive(identifier)
}

func TestSharedClientReuseKeepsTab(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)

	for range constant.ChromiumFixtureSharedCycleCount {
		assert.StringContains(t, "quiet", s.Body(identifier))
	}

	assert.Integer(t, 1, s.Client.TargetCount())
	s.AssertTabAlive(identifier)
}

func TestCancelDerivedTargetContextKeepsTab(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	target, f := s.Client.TargetContext(identifier)
	assert.NoError(t, f)
	x, cancel := context.WithCancel(target)
	body, e := chromedp.Run(
		x,
		chromedp.OuterHTML(constant.ChromiumBodySelector),
	)
	assert.NoError(t, e)
	assert.StringContains(t, "quiet", body)
	cancel()
	s.AssertTabAlive(identifier)
}

func TestCancelAcquiredTargetContextTakesTab(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	x, cancel := chromedp.NewContext(
		s.Client.Context(),
		chromedp.WithTargetID(target.ID(identifier)),
	)
	body, e := chromedp.Run(
		x,
		chromedp.OuterHTML(constant.ChromiumBodySelector),
	)
	assert.NoError(t, e)
	assert.StringContains(t, "quiet", body)
	cancel()
	s.AssertTabGone(identifier)
}

func TestDetachOnCancelKeepsTabOnLiveConnection(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	x, cancel := chromedp.NewContext(
		s.Client.Context(),
		chromedp.WithTargetID(target.ID(identifier)),
		chromedp.WithDetachOnCancel(),
	)
	body, e := chromedp.Run(
		x,
		chromedp.OuterHTML(constant.ChromiumBodySelector),
	)
	assert.NoError(t, e)
	assert.StringContains(t, "quiet", body)
	cancel()
	s.AssertTabAlive(identifier)
}

func TestWatchRecordsTargetDestroyed(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	w := lifetime_tester.New(t)
	destroyed := w.WatchKind(s, constant.ChromiumEventKindDestroyed)
	assert.NoError(t, s.Client.CloseTab(t.Context(), identifier))
	w.AwaitTarget(destroyed, identifier)
}

func TestTargetCachePrunesOnDestroy(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.StringContains(t, "quiet", s.Body(identifier))
	assert.Integer(t, 1, s.Client.TargetCount())
	assert.NoError(t, s.Client.CloseTab(t.Context(), identifier))
	time.Sleep(2 * time.Second)
	assert.Integer(t, 0, s.Client.TargetCount())
}

func TestFirstCallUnderDerivedDeadlineStrandsTarget(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	target, f := s.Client.TargetContext(identifier)
	assert.NoError(t, f)
	x, cancel := context.WithTimeout(
		target,
		constant.ChromiumFixtureEventTimeout,
	)
	_, e := chromedp.Run(x, chromedp.Evaluate[int](constant.ChromiumFixtureSum))
	assert.NoError(t, e)
	cancel()
	s.AssertTabAlive(identifier)
	p := protocol.NewIdentifier(
		s.Client,
		identifier,
	).WithTimeout(constant.ChromiumFixtureCallTimeout)
	var sum int
	stranded := p.Evaluate(t.Context(), constant.ChromiumFixtureSum, &sum)
	assert.True(t, timeout.Is(stranded))
}

func TestEvaluateTimeoutKeepsTabUsable(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.NewIdentifier(
		s.Client,
		identifier,
	).WithTimeout(constant.ChromiumFixtureCallTimeout)
	var result any
	hung := p.EvaluatePromise(
		t.Context(),
		constant.ChromiumFixtureHungPromise,
		&result,
	)
	assert.True(t, timeout.Is(hung))
	assert.Nil(t, connection.Classify(hung))
	assert.StringContains(t, "browser tab: did not answer within", hung.Error())
	s.AssertTabAlive(identifier)
	var sum int
	answered := p.Evaluate(t.Context(), constant.ChromiumFixtureSum, &sum)
	assert.NoError(t, answered)
	assert.Integer(t, 2, sum)
}

func TestResumePageRunsFrozenTimers(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	x, e := s.Client.AcquireTarget(identifier)
	assert.NoError(t, e)
	_, e = chromedp.Call(
		x,
		page.SetWebLifecycleState,
		page.SetWebLifecycleStateParams{
			State: page.SetWebLifecycleStateStateFrozen,
		},
	)
	assert.NoError(t, e)
	p := protocol.NewIdentifier(
		s.Client,
		identifier,
	).WithTimeout(constant.ChromiumFixtureCallTimeout)
	var stalled string
	assert.True(
		t,
		timeout.Is(
			p.EvaluatePromise(
				t.Context(),
				constant.ChromiumFixtureTimer,
				&stalled,
			),
		),
	)
	assert.NoError(t, p.ResumePage(t.Context()))
	var fired string
	assert.NoError(
		t,
		p.WithTimeout(constant.ChromiumFixtureEventTimeout).EvaluatePromise(
			t.Context(),
			constant.ChromiumFixtureTimer,
			&fired,
		),
	)
	assert.String(t, "timer", fired)
}
