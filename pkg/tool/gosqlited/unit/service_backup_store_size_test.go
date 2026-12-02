package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"testing"
)

func TestStoreSizeCountsLog(t *testing.T) {
	s := service_tester.New(t)
	s.LeaveStaleLog("alfa")
	path := s.Path("alfa")
	log := system.FileSize(join.Empty(path, constant.WalSuffix))
	assert.True(t, log > 0)
	v, e := s.Backup().StoreSize("alfa")
	assert.FatalOnError(t, e)
	assert.Any(t, system.FileSize(path)+log, v)
}

func TestStoreSizeWithoutLog(t *testing.T) {
	s := service_tester.New(t)
	path := s.Path("alfa")
	assert.False(t, system.FileExists(join.Empty(path, constant.WalSuffix)))
	v, e := s.Backup().StoreSize("alfa")
	assert.FatalOnError(t, e)
	assert.Any(t, system.FileSize(path), v)
}

func TestStoreSizeUnknownInstance(t *testing.T) {
	_, e := service_tester.New(t).Backup().StoreSize("zulu")
	assert.True(t, not_found.Is(e))
}
