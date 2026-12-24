package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/publish_tester"
	"testing"
	"time"
)

func TestPublishWhoseCallerLeftCommitsNothing(t *testing.T) {
	o := publish_tester.New(t)
	o.CreateRoot()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, e := o.Service.Publish(x)
	assert.True(t, errors.Is(e, context.Canceled))
	assert.Count(t, 0, o.Forge.Commits())
}

func TestPublishWhoseCallerLeftAfterCommitIsMarked(t *testing.T) {
	o := publish_tester.New(t)
	o.CreateRoot()
	o.Forge.Hold(o.Forge.CommitActions)
	x, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, _, e := o.Service.Publish(x)
		done <- e
	}()
	<-o.Forge.Entered(o.Forge.CommitActions)
	cancel()
	o.Forge.Release(o.Forge.CommitActions)
	var e error

	select {
	case e = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("publish never returned")
	}

	assert.Count(t, 1, o.Forge.Commits())
	root, f := o.Service.Authority(t.Context(), constant.RootAuthority)
	assert.NoError(t, f)
	assert.NotNil(t, root.Published)
	assert.NoError(t, e)
}
