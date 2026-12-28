package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestSentLogIsStoredAndListed(t *testing.T) {
	s := base.New(t)
	c := s.Client(generativeConstant.ModelContextTestToken)
	b := service_tester.ZippedLog(t, "bravo")
	assert.NoError(
		t,
		c.PutLogFile(t.Context(), gw2Constant.FixtureLog, bytes.NewReader(b)),
	)
	files, e := c.GetLogFiles(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, files)
	assert.String(t, "20261024-201500.zevtc", files[0].Name)
	assert.Integer(t, len(b), int(files[0].Size))
	path := filepath.Join(s.Logs, gw2Constant.FixtureLog)
	assert.String(
		t,
		string(b),
		string(system.MustReadBytes(s.Logs, gw2Constant.FixtureLog)),
	)
	i, f := os.Stat(path)
	assert.NoError(t, f)
	assert.String(t, "-rw-r--r--", i.Mode().String())
	assert.String(t, "20261024-201500.zevtc", strings.Join(s.LogFolder(), " "))
}

func TestLogSentAgainReplacesItsFile(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()

	for _, content := range []string{"charlie", "delta"} {
		assert.NoError(
			t,
			v.StoreLogFile(
				gw2Constant.FixtureLog,
				bytes.NewReader(service_tester.ZippedLog(t, content)),
			),
		)
	}

	assert.String(
		t,
		string(service_tester.ZippedLog(t, "delta")),
		string(system.MustReadBytes(o.Logs, gw2Constant.FixtureLog)),
	)
}

func TestLogHasNoNameUntilItIsComplete(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()
	b := service_tester.ZippedLog(t, "echo")
	r, w := io.Pipe()
	defer errors.PanicClose(r)
	stored := make(chan error, 1)
	go func() { stored <- v.StoreLogFile(gw2Constant.FixtureLog, r) }()
	_, e := w.Write(b[:len(b)/2])
	assert.NoError(t, e)
	files, f := v.LogFiles()
	assert.NoError(t, f)
	assert.Count(t, 0, files)
	assert.False(
		t,
		system.FileExists(filepath.Join(o.Logs, gw2Constant.FixtureLog)),
	)
	_, e = w.Write(b[len(b)/2:])
	assert.NoError(t, e)
	assert.NoError(t, w.Close())
	assert.NoError(t, <-stored)
	files, f = v.LogFiles()
	assert.NoError(t, f)
	assert.Count(t, 1, files)
}

func TestHalfLogIsRefusedQuietly(t *testing.T) {
	s := base.New(t)
	b := service_tester.ZippedLog(t, "foxtrot")
	e := s.Client(generativeConstant.ModelContextTestToken).PutLogFile(
		t.Context(),
		gw2Constant.FixtureLog,
		bytes.NewReader(b[:len(b)-4]),
	)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "not a complete zip", e.Error())
	assert.Count(t, 0, s.LogFolder())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestLogCutOffMidwayLeavesNothing(t *testing.T) {
	o := service_tester.New(t)
	b := service_tester.ZippedLog(t, "golf")
	e := o.Service().StoreLogFile(
		gw2Constant.FixtureLog,
		io.MultiReader(
			bytes.NewReader(b),
			iotest.ErrReader(io.ErrUnexpectedEOF),
		),
	)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "cut off", e.Error())
	assert.Count(t, 0, o.LogFolder())
}

func TestOnlyZippedLogNamesAreStored(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()

	for _, name := range []string{
		"20261024-201500",
		"20261024-201500.zip",
		"../20261024-201500.zevtc",
		"hotel.zevtc",
		".zevtc",
	} {
		assert.True(
			t,
			validation.Is(
				v.StoreLogFile(
					name,
					bytes.NewReader(service_tester.ZippedLog(t, "india")),
				),
			),
		)
	}

	assert.Count(t, 0, o.LogFolder())
}

func TestRawLogIsNotListed(t *testing.T) {
	o := service_tester.New(t)

	for _, name := range []string{"20261024-201500", ".upload-1", gw2Constant.FixtureLaterLog} {
		system.WriteFile(filepath.Join(o.Logs, name), []byte("j"), 0o600)
	}

	files, e := o.Service().LogFiles()
	assert.NoError(t, e)
	assert.Count(t, 1, files)
	assert.String(t, "20261024-203000.zevtc", files[0].Name)
}

func TestMissingLogFolderIsError(t *testing.T) {
	s := base.New(t)
	assert.NoError(t, os.Remove(s.Logs))
	_, e := s.Client(
		generativeConstant.ModelContextTestToken,
	).GetLogFiles(t.Context())
	assert.Error(t, e)
	assert.Count(t, 1, s.Reporter.Events())
}

func TestStaleUploadIsClearedAndRunningOneStays(t *testing.T) {
	o := service_tester.New(t)
	old := time.Now().Add(-25 * time.Hour)

	for _, name := range []string{".upload-old", ".upload-new", gw2Constant.FixtureLog} {
		path := filepath.Join(o.Logs, name)
		system.WriteFile(path, []byte("k"), 0o600)

		if name != ".upload-new" {
			assert.NoError(t, os.Chtimes(path, old, old))
		}
	}

	assert.Count(t, 0, o.Service().ClearStaleUploads(t.Context()))
	assert.String(
		t,
		".upload-new 20261024-201500.zevtc",
		strings.Join(o.LogFolder(), " "),
	)
}
