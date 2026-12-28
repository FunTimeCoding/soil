//go:build windows

package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/windows_service"
	"golang.org/x/sys/windows/svc"
	"testing"
)

func TestStopRequestEndsBodyThroughItsContext(t *testing.T) {
	for _, request := range []svc.Cmd{svc.Stop, svc.Shutdown} {
		requests := make(chan svc.ChangeRequest, 1)
		changes := make(chan svc.Status, 8)
		finished := false
		requests <- svc.ChangeRequest{Cmd: request}
		specific, code := windows_service.New(
			func(x context.Context) {
				<-x.Done()
				finished = true
			},
		).Execute(nil, requests, changes)
		assert.True(t, finished)
		assert.False(t, specific)
		assert.Integer(t, 0, int(code))
		close(changes)
		var states []svc.State

		for c := range changes {
			states = append(states, c.State)
		}

		assert.Count(t, 3, states)
		assert.True(t, states[0] == svc.StartPending)
		assert.True(t, states[1] == svc.Running)
		assert.True(t, states[2] == svc.StopPending)
	}
}

func TestBodyEndingUnaskedIsFailure(t *testing.T) {
	specific, code := windows_service.New(func(context.Context) {}).Execute(
		nil,
		make(chan svc.ChangeRequest),
		make(chan svc.Status, 8),
	)
	assert.True(t, specific)
	assert.Integer(t, 1, int(code))
}

func TestInterrogationIsAnsweredWithStatus(t *testing.T) {
	requests := make(chan svc.ChangeRequest, 2)
	changes := make(chan svc.Status, 8)
	requests <- svc.ChangeRequest{
		Cmd:           svc.Interrogate,
		CurrentStatus: svc.Status{State: svc.Paused},
	}
	requests <- svc.ChangeRequest{Cmd: svc.Stop}
	windows_service.New(
		func(x context.Context) { <-x.Done() },
	).Execute(nil, requests, changes)
	<-changes
	<-changes
	assert.True(t, (<-changes).State == svc.Paused)
}
