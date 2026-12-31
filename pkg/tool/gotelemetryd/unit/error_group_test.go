package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"testing"
)

func TestGroupKeyIgnoresValueLineAndService(t *testing.T) {
	assert.String(
		t,
		base.Report("alfa", "one", "read", "serve").GroupKey(),
		base.Report("bravo", "another", "read", "serve").GroupKey(),
	)
}

func TestGroupKeyDiffersByPath(t *testing.T) {
	assert.True(
		t,
		base.Report("alfa", "one", "read", "serve").GroupKey() !=
			base.Report("alfa", "one", "read", "work").GroupKey(),
	)
}

func TestGroupKeyDiffersByType(t *testing.T) {
	other := base.Report("alfa", "one", "read")
	other.Exceptions[0].Type = "bravoError"
	assert.True(
		t,
		base.Report("alfa", "one", "read").GroupKey() != other.GroupKey(),
	)
}

func TestGroupKeyIgnoresForeignFrames(t *testing.T) {
	other := base.Report("alfa", "one", "library", "serve")
	other.Exceptions[0].Frames[0].Own = false
	assert.String(
		t,
		base.Report("alfa", "one", "serve").GroupKey(),
		other.GroupKey(),
	)
}

func TestGroupKeyWithoutOwnFramesTakesAll(t *testing.T) {
	one := base.Report("alfa", "one", "library")
	one.Exceptions[0].Frames[0].Own = false
	other := base.Report("alfa", "one", "runtime")
	other.Exceptions[0].Frames[0].Own = false
	assert.True(t, one.GroupKey() != other.GroupKey())
}

func TestGroupKeyFingerprintOutranksPath(t *testing.T) {
	one := base.Report("alfa", "one", "read")
	one.Fingerprint = []string{"refused", "host"}
	other := base.Report("alfa", "one", "write")
	other.Fingerprint = []string{"refused", "host"}
	assert.String(t, one.GroupKey(), other.GroupKey())
	other.Fingerprint = []string{"refused", "other"}
	assert.True(t, one.GroupKey() != other.GroupKey())
}

func TestGroupKeyWithoutExceptionTakesMessage(t *testing.T) {
	one := error_report.New("alfa", "v1")
	one.Message = "one"
	other := error_report.New("alfa", "v1")
	other.Message = "other"
	assert.True(t, one.GroupKey() != other.GroupKey())
	assert.String(t, "one", one.Title())
}
