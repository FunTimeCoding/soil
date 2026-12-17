package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/measure/registry"
	"github.com/funtimecoding/soil/pkg/measure/types/language_query"
	"testing"
)

func TestFilterNarrows(t *testing.T) {
	r := registry.NewDefault().Filter([]string{"go", "yaml"})
	assert.Count(t, 2, r.Languages())
	assert.String(t, "Go", r.Language(language_query.New().Path("a.go")).Name)
	assert.String(
		t,
		"Go",
		r.Language(language_query.New().Path("a_test.go")).Name,
	)
	assert.Nil(t, r.Language(language_query.New().Path("a.php")))
}

func TestFilterEmptyKeepsAll(t *testing.T) {
	r := registry.NewDefault()
	assert.Count(t, len(r.Languages()), r.Filter(nil).Languages())
}

func TestFilterUnknownPanics(t *testing.T) {
	assert.Panic(t, func() { registry.NewDefault().Filter([]string{"cobol"}) })
}
