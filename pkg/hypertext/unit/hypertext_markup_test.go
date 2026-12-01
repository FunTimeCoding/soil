package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/hypertext"
	"strings"
	"testing"
)

func TestMarkupRendersDocument(t *testing.T) {
	assert.String(
		t,
		"<html><head><title>alfa</title></head><body><p>bravo</p></body></html>",
		hypertext.Markup(
			hypertext.Document(
				strings.NewReader("<title>alfa</title><p>bravo</p>"),
			),
		),
	)
}
