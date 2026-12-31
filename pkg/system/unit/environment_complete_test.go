package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"testing"
)

func TestCompleteGroupAbsent(t *testing.T) {
	assert.False(t, environment.Complete("SOIL_ALFA", "SOIL_BRAVO"))
}

func TestCompleteGroupSet(t *testing.T) {
	t.Setenv("SOIL_ALFA", "charlie")
	t.Setenv("SOIL_BRAVO", "delta")
	assert.True(t, environment.Complete("SOIL_ALFA", "SOIL_BRAVO"))
}
