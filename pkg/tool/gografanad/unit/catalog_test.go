package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/unit/dashboard_tester"
	"path/filepath"
	"testing"
)

func TestCatalogLoadsEveryFile(t *testing.T) {
	d := dashboard_tester.New(t).Dashboards()
	assert.Count(t, 3, d)
	assert.String(t, "alfa", d[0].Identifier)
	assert.String(t, "Alfa", d[0].Title)
	assert.Count(t, 5, d[0].Panels)
	assert.String(t, "bravo", d[1].Identifier)
	assert.String(t, "charlie", d[2].Identifier)
}

func TestCatalogUnknownWidthPanics(t *testing.T) {
	directory := t.TempDir()
	system.SaveFile(
		filepath.Join(directory, "alfa.yaml"),
		"title: Alfa\npanels:\n- stat: Bravo\n  query: up\n  width: tenth\n",
	)
	assert.PanicContains(
		t,
		"width not quarter, third, half or full",
		func() { catalog.Load(directory) },
	)
}

func TestCatalogLegendOutsideSeriesPanics(t *testing.T) {
	directory := t.TempDir()
	system.SaveFile(
		filepath.Join(directory, "alfa.yaml"),
		"title: Alfa\npanels:\n- stat: Bravo\n  query: up\n  legend: x\n",
	)
	assert.PanicContains(
		t,
		"legend on a panel not a series",
		func() { catalog.Load(directory) },
	)
}

func TestCatalogUnknownKeyPanics(t *testing.T) {
	directory := t.TempDir()
	system.SaveFile(
		filepath.Join(directory, "alfa.yaml"),
		"title: Alfa\npanels:\n- stat: Bravo\n  qeury: up\n",
	)
	assert.PanicContains(t, "qeury", func() { catalog.Load(directory) })
}

func TestCatalogTwoKindsPanics(t *testing.T) {
	directory := t.TempDir()
	system.SaveFile(
		filepath.Join(directory, "alfa.yaml"),
		"title: Alfa\npanels:\n- stat: Bravo\n  table: Charlie\n  query: up\n",
	)
	assert.PanicContains(
		t,
		"exactly one kind",
		func() { catalog.Load(directory) },
	)
}

func TestCatalogPanelWithoutQueryPanics(t *testing.T) {
	directory := t.TempDir()
	system.SaveFile(
		filepath.Join(directory, "alfa.yaml"),
		"title: Alfa\npanels:\n- stat: Bravo\n",
	)
	assert.PanicContains(t, "without query", func() { catalog.Load(directory) })
}

func TestCatalogSeveralHomesPanics(t *testing.T) {
	directory := t.TempDir()

	for _, name := range []string{"alfa.yaml", "bravo.yaml"} {
		system.SaveFile(
			filepath.Join(directory, name),
			"title: Alfa\nhome: true\npanels:\n- stat: Bravo\n  query: up\n",
		)
	}

	assert.PanicContains(
		t,
		"several home dashboards",
		func() { catalog.Load(directory) },
	)
}

func TestCatalogEmptyDirectoryPanics(t *testing.T) {
	assert.PanicContains(
		t,
		"no dashboard files",
		func() { catalog.Load(t.TempDir()) },
	)
}

func TestCatalogInvalidFileNamePanics(t *testing.T) {
	directory := t.TempDir()
	system.SaveFile(
		filepath.Join(directory, "alfa bravo.yaml"),
		"title: Alfa\npanels:\n- stat: Bravo\n  query: up\n",
	)
	assert.PanicContains(
		t,
		"not a grafana identifier",
		func() { catalog.Load(directory) },
	)
}
