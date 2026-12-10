package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/failure/unit/failure_tester"
	"testing"
	"time"
)

type alfa interface {
	Alfa() error
}

func TestFailureReachesOnlyMethodItNames(t *testing.T) {
	f := failure_tester.New()
	f.Fail(f.Bravo, errors.New("bravo refused"))
	assert.FatalOnError(t, f.Alfa())
	assert.String(t, "bravo refused", f.Bravo().Error())
}

func TestFailureSetOnOneMockReachesNoOther(t *testing.T) {
	f := failure_tester.New()
	g := failure_tester.New()
	f.Fail(f.Alfa, errors.New("alfa refused"))
	assert.FatalOnError(t, g.Alfa())
}

func TestMethodThroughInterfaceIsRefused(t *testing.T) {
	f := failure_tester.New()
	var a alfa = f
	assert.Panic(t, func() { f.Fail(a.Alfa, errors.New("never")) })
}

func TestUnheldWaitAnswersItsFailure(t *testing.T) {
	f := failure_tester.New()
	assert.FatalOnError(t, f.Charlie(t.Context()))
	f.Fail(f.Charlie, errors.New("charlie refused"))
	assert.String(t, "charlie refused", f.Charlie(t.Context()).Error())
}

func TestHeldMethodWaitsForItsContext(t *testing.T) {
	f := failure_tester.New()
	f.Hold(f.Charlie)
	x, cancel := context.WithCancel(t.Context())
	answered := make(chan error, 1)
	go func() { answered <- f.Charlie(x) }()
	<-f.Entered(f.Charlie)

	select {
	case e := <-answered:
		t.Fatalf("a held method answered before its context ended: %v", e)
	case <-time.After(50 * time.Millisecond):
	}

	cancel()

	select {
	case e := <-answered:
		assert.ErrorIs(t, e, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("a held method did not answer once its context ended")
	}
}

func TestEnteredOnUnheldMethodIsRefused(t *testing.T) {
	f := failure_tester.New()
	assert.Panic(t, func() { f.Entered(f.Charlie) })
}

func TestReleasedMethodContinues(t *testing.T) {
	f := failure_tester.New()
	f.Hold(f.Charlie)
	answered := make(chan error, 1)
	go func() { answered <- f.Charlie(t.Context()) }()
	<-f.Entered(f.Charlie)
	f.Release(f.Charlie)

	select {
	case e := <-answered:
		assert.FatalOnError(t, e)
	case <-time.After(time.Second):
		t.Fatal("a released method did not answer")
	}
}

func TestReleasedMethodAnswersItsFailure(t *testing.T) {
	f := failure_tester.New()
	f.Hold(f.Charlie)
	f.Fail(f.Charlie, errors.New("charlie refused"))
	answered := make(chan error, 1)
	go func() { answered <- f.Charlie(t.Context()) }()
	<-f.Entered(f.Charlie)
	f.Release(f.Charlie)

	select {
	case e := <-answered:
		assert.String(t, "charlie refused", e.Error())
	case <-time.After(time.Second):
		t.Fatal("a released method did not answer")
	}
}

func TestReleaseOnUnheldMethodIsRefused(t *testing.T) {
	f := failure_tester.New()
	assert.Panic(t, func() { f.Release(f.Charlie) })
}
