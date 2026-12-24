package inspection_export

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/integration/inspection_export/inspection_tester"
	"testing"
)

func TestInspectionSortsEachFindingIntoOneCategory(t *testing.T) {
	f := inspection_tester.Read(t, nil)
	assert.Count(t, 5, f)
	assert.String(t, "pkg/alfa/bravo.go", f[0].Path)
	assert.Integer(t, 1, f[0].Line)
	assert.String(t, "declined", f[0].Category)
	assert.String(t, "Typo: In word 'alfa'", f[0].Description)
	assert.String(t, "pkg/alfa/bravo.go", f[1].Path)
	assert.Integer(t, 3, f[1].Line)
	assert.String(t, "open", f[1].Category)
	assert.String(t, "GoUnusedParameter", f[1].Inspection)
	assert.String(t, "WARNING", f[1].Severity)
	assert.String(t, "Unused parameter charlie", f[1].Description)
	assert.String(t, "charlie", f[1].Element)
	assert.String(t, "pkg/alfa/generated.go", f[2].Path)
	assert.String(t, "SpellCheckingInspection", f[2].Inspection)
	assert.String(t, "generated", f[2].Category)
	assert.String(t, "pkg/alfa/generated.go", f[3].Path)
	assert.String(t, "generated", f[3].Category)
	assert.String(t, "pkg/foxtrot/gone.go", f[4].Path)
	assert.String(t, "gone", f[4].Category)
	assert.String(t, "Cannot resolve symbol 'golf'", f[4].Description)
}

func TestInspectionKeepsToPaths(t *testing.T) {
	f := inspection_tester.Read(t, []string{"pkg/foxtrot"})
	assert.Count(t, 1, f)
	assert.String(t, "pkg/foxtrot/gone.go", f[0].Path)
}
