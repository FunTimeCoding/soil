package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"testing"
)

func TestCreatedFlagCarriesBothTimes(t *testing.T) {
	s := security_tester.New(t).Store()
	v := flag.Stub()
	v.Subject = vulnerabilityConstant.FixtureIdentifier
	assert.NoError(t, s.Create(t.Context(), v))
	stored, e := s.Flag(t.Context(), vulnerabilityConstant.FixtureIdentifier)
	assert.NoError(t, e)
	assert.False(t, stored.CreateTime.IsZero())
	assert.False(t, stored.UpdateTime.IsZero())
}

func TestPutSystemAgainKeepsCreateTime(t *testing.T) {
	s := security_tester.New(t).Store()
	first := system.Stub()
	first.Name = "alfa"
	assert.NoError(t, s.PutSystem(t.Context(), first, nil))
	created, e := s.System(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.False(t, created.CreateTime.IsZero())
	again := system.Stub()
	again.Name = "alfa"
	assert.NoError(t, s.PutSystem(t.Context(), again, nil))
	updated, f := s.System(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.True(t, updated.CreateTime.Equal(created.CreateTime))
	assert.False(t, updated.UpdateTime.Before(created.UpdateTime))
}
