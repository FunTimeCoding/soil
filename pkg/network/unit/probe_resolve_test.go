package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe"
	"github.com/funtimecoding/soil/pkg/network/unit/name_server"
	"testing"
)

func TestResolveAddressAtServer(t *testing.T) {
	s := name_server.New(t)
	r, e := probe.New(constant.ProbeTimeout).Resolve(
		context.Background(),
		constant.FixtureDomainName,
		"a",
		s.Address(),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "A", r.Kind)
	assert.String(t, s.Address(), r.Server)
	assert.Strings(t, []string{"192.0.2.7"}, r.Records)
	assert.String(t, "", r.Failure)
}

func TestResolveTextAtServer(t *testing.T) {
	s := name_server.New(t)
	r, e := probe.New(constant.ProbeTimeout).Resolve(
		context.Background(),
		constant.FixtureDomainName,
		constant.KindText,
		s.Address(),
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"bravo text"}, r.Records)
}

func TestResolveUnknownNameFailure(t *testing.T) {
	s := name_server.New(t)
	r, e := probe.New(constant.ProbeTimeout).Resolve(
		context.Background(),
		"nonexistent.example.",
		constant.KindAddress,
		s.Address(),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, r.Records)
	assert.StringContains(t, "no such host", r.Failure)
}

func TestResolveUnknownKindRefused(t *testing.T) {
	_, e := probe.New(constant.ProbeTimeout).Resolve(
		context.Background(),
		constant.FixtureDomainName,
		"bogus",
		"",
	)
	assert.True(t, validation.Is(e))
}

func TestResolveDefaultServerSystem(t *testing.T) {
	r, e := probe.New(constant.ProbeTimeout).Resolve(
		context.Background(),
		"localhost",
		constant.KindAddress,
		"",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "system", r.Server)
}
