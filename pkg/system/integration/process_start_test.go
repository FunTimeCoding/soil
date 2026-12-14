package integration

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/process"
	"os"
	"testing"
	"time"
)

func TestProcessListingCarriesOwnStart(t *testing.T) {
	for _, p := range process.New().Processes() {
		if p.Identifier != int32(os.Getpid()) {
			continue
		}

		assert.True(t, p.Start.Before(time.Now()))
		assert.True(t, p.Start.After(time.Now().Add(-time.Hour)))

		return
	}

	t.Fatalf("own process %d not listed", os.Getpid())
}
