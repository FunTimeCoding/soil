package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestFrontendsReadsLayout(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/web/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendNewSample),
	}
	v["pkg/tool/gotestd/web/mount.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendMountSample),
	}
	f := scan_tester.Frontends(v)
	assert.Integer(t, 1, len(f))
	assert.String(t, "Straw", f[0].Theme)
	assert.Boolean(t, true, f[0].Style)
	assert.Boolean(t, true, f[0].Palette)
	assert.Boolean(t, true, f[0].PaletteRoute)
	assert.Integer(t, 2, f[0].Items)
	assert.Boolean(t, false, f[0].Live)
	assert.Boolean(t, true, f[0].Favicon)
	assert.Boolean(t, true, f[0].FaviconRoute)
}

func TestFrontendsSkipsNonLayoutWebPackage(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/web/new.go"] = &fstest.MapFile{
		Data: []byte("package web\n\nfunc Get() {}\n"),
	}
	assert.Integer(t, 0, len(scan_tester.Frontends(v)))
}

func TestFrontendsReportsMissingRoutes(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/web/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendNewSample),
	}
	f := scan_tester.Frontends(v)
	assert.Integer(t, 1, len(f))
	assert.Boolean(t, true, f[0].Palette)
	assert.Boolean(t, false, f[0].PaletteRoute)
	assert.Boolean(t, true, f[0].Favicon)
	assert.Boolean(t, false, f[0].FaviconRoute)
}

func TestFrontendWithoutIconReported(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/web/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendPlainSample),
	}
	f := scan_tester.Frontends(v)
	assert.Integer(t, 1, len(f))
	assert.Boolean(t, false, f[0].Favicon)
}

func TestFrontendWithNothingToListHasNoPalette(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/web/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendPlainSample),
	}
	f := scan_tester.Frontends(v)
	assert.Integer(t, 1, len(f))
	assert.Boolean(t, false, f[0].Palette)
	assert.String(t, "?", f[0].Theme)
}

func TestOnlyViewsMountServesIconAndPalette(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/web/new.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendNewSample),
	}
	v["pkg/tool/gotestd/web/mount.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureFrontendAuthorizationMount),
	}
	f := scan_tester.Frontends(v)
	assert.Boolean(t, false, f[0].PaletteRoute)
	assert.Boolean(t, false, f[0].FaviconRoute)
}
