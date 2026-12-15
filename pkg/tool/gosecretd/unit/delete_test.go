package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/base"
	"net/http"
	"testing"
)

func TestDeleteOfEmptiedSecretRemovesIt(t *testing.T) {
	s := base.New(t)
	s.Source.AddSecret("alfa/bravo", map[string]string{})
	r, e := s.GeneratedClient().DeleteSecretWithResponse(
		context.Background(),
		&client.DeleteSecretParams{Path: "alfa/bravo"},
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa/bravo", r.JSON200.Path)
	show, f := s.GeneratedClient().ShowSecretWithResponse(
		context.Background(),
		&client.ShowSecretParams{Path: "alfa/bravo"},
	)
	assert.FatalOnError(t, f)
	assert.Integer(t, http.StatusNotFound, show.StatusCode())
}

func TestDeleteOfSecretWithKeysIsRefusedNamingThem(t *testing.T) {
	s := base.New(t)
	s.Source.AddSecret(
		"alfa/bravo",
		map[string]string{"CHARLIE": "delta-value", "ECHO": "foxtrot-value"},
	)
	r, e := s.GeneratedClient().DeleteSecretWithResponse(
		context.Background(),
		&client.DeleteSecretParams{Path: "alfa/bravo"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusConflict, r.StatusCode())
	assert.StringContains(t, "CHARLIE, ECHO", r.JSON409.Error)
	assert.Any(
		t,
		map[string]string{"CHARLIE": "delta-value", "ECHO": "foxtrot-value"},
		s.Source.Stored("alfa/bravo"),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestDeleteOfMissingSecretIsNotFound(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().DeleteSecretWithResponse(
		context.Background(),
		&client.DeleteSecretParams{Path: "alfa/missing"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusNotFound, r.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestDeleteRefusedByPolicyIsCaptured(t *testing.T) {
	s := base.New(t)
	s.Source.AddSecret("alfa/bravo", map[string]string{})
	s.Source.FailWrite(errors.New("permission denied"))
	r, e := s.GeneratedClient().DeleteSecretWithResponse(
		context.Background(),
		&client.DeleteSecretParams{Path: "alfa/bravo"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusInternalServerError, r.StatusCode())
	assert.Count(t, 1, s.Reporter.Events())
}

func TestDeleteSecretToolRefusesKeysWithoutCapture(t *testing.T) {
	s := base.New(t)
	s.Source.AddSecret(
		"alfa/bravo",
		map[string]string{"CHARLIE": "delta-value"},
	)
	assert.StringContains(
		t,
		"alfa/bravo still holds CHARLIE; remove its keys first",
		s.Tools().MustCallToolError(
			constant.DeleteSecret,
			map[string]any{"path": "alfa/bravo"},
		),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestDeleteSecretToolRemovesEmptiedSecret(t *testing.T) {
	s := base.New(t)
	s.Source.AddSecret(
		"alfa/bravo",
		map[string]string{"CHARLIE": "delta-value"},
	)
	c := s.Tools()
	c.MustCallTool(
		constant.RemoveSecretKey,
		map[string]any{"path": "alfa/bravo", "key": "CHARLIE"},
	)
	c.MustCallTool(constant.DeleteSecret, map[string]any{"path": "alfa/bravo"})
	assert.Nil(t, s.Source.Stored("alfa/bravo"))
}

func TestDeleteOfClimbingPathIsRefused(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().DeleteSecretWithResponse(
		context.Background(),
		&client.DeleteSecretParams{Path: "../bravo"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
}
