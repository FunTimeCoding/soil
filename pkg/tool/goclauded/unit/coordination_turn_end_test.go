package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestTurnEndRecordsBoundary(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	assert.Nil(t, s.Store.GetSession(a.UUID).LastTurnEndTime)
	response, e := s.RESTClient().PostTurnEndWithResponse(
		context.Background(),
		client.PostTurnEndJSONRequestBody{Session: a.UUID},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, response.StatusCode())
	assert.NotNil(t, s.Store.GetSession(a.UUID).LastTurnEndTime)
}

func TestTurnEndAfterPromptReadsIdle(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.CheckLive()
	s.Store.Advance(time.Minute)
	response, e := s.RESTClient().PostTurnEndWithResponse(
		context.Background(),
		client.PostTurnEndJSONRequestBody{Session: a.UUID},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, response.StatusCode())
	r := s.Store.GetSession(a.UUID)
	assert.True(t, r.LastTurnEndTime.After(*r.LastPromptTime))
}

func TestPromptAfterTurnEndReadsWorking(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	response, e := s.RESTClient().PostTurnEndWithResponse(
		context.Background(),
		client.PostTurnEndJSONRequestBody{Session: a.UUID},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, response.StatusCode())
	s.Store.Advance(time.Minute)
	a.CheckLive()
	r := s.Store.GetSession(a.UUID)
	assert.True(t, r.LastPromptTime.After(*r.LastTurnEndTime))
}

func TestTurnEndForUnknownSessionSucceeds(t *testing.T) {
	s := base.New(t)
	s.NewSession()
	response, e := s.RESTClient().PostTurnEndWithResponse(
		context.Background(),
		client.PostTurnEndJSONRequestBody{Session: uuid.New().String()},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, response.StatusCode())
}
