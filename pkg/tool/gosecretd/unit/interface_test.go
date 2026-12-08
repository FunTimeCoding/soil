package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/base"
	"net/http"
	"testing"
)

func TestShowOfMissingSecretIsNotFound(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().ShowSecretWithResponse(
		context.Background(),
		&client.ShowSecretParams{Path: "alfa/missing"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusNotFound, r.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestPutAndRevealOverInterface(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	p, e := c.PutSecretWithResponse(
		context.Background(),
		&client.PutSecretParams{Path: "alfa/bravo"},
		client.PutSecretJSONRequestBody{
			Values: map[string]string{"CHARLIE": "delta-value"},
		},
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"CHARLIE"}, p.JSON200.Keys)
	r, f := c.RevealSecretWithResponse(
		context.Background(),
		&client.RevealSecretParams{Path: "alfa/bravo", Key: "CHARLIE"},
	)
	assert.FatalOnError(t, f)
	assert.String(t, "delta-value", r.JSON200.Value)
}

func TestRemoveOverInterfaceLeavesKeyUnrevealable(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	s.Source.AddSecret(
		"alfa/bravo",
		map[string]string{"CHARLIE": "delta-value", "ECHO": "foxtrot-value"},
	)
	d, e := c.DeleteSecretValueWithResponse(
		context.Background(),
		&client.DeleteSecretValueParams{Path: "alfa/bravo", Key: "ECHO"},
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"CHARLIE"}, d.JSON200.Keys)
	r, f := c.RevealSecretWithResponse(
		context.Background(),
		&client.RevealSecretParams{Path: "alfa/bravo", Key: "ECHO"},
	)
	assert.FatalOnError(t, f)
	assert.Integer(t, http.StatusNotFound, r.StatusCode())
}

func TestRemoveFromMissingSecretIsNotFound(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().DeleteSecretValueWithResponse(
		context.Background(),
		&client.DeleteSecretValueParams{Path: "alfa/missing", Key: "ECHO"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusNotFound, r.StatusCode())
}

func TestPutWithoutValuesIsRefused(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().PutSecretWithResponse(
		context.Background(),
		&client.PutSecretParams{Path: "alfa/bravo"},
		client.PutSecretJSONRequestBody{Values: map[string]string{}},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
}
