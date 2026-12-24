package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/camel"
	"github.com/funtimecoding/soil/pkg/strings/snake"
	"testing"
)

func TestCamelToSnake(t *testing.T) {
	assert.String(t, "add_file_to_tar", camel.Snake("addFileToTar"))
	assert.String(t, "serve_http", camel.Snake("ServeHTTP"))
	assert.String(t, "http_server", camel.Snake("HTTPServer"))
	assert.String(t, "name_2", camel.Snake("name2"))
	assert.String(t, "already_snake", camel.Snake("already_snake"))
	assert.String(t, "new", camel.Snake("New"))
}

func TestCamelFromSnake(t *testing.T) {
	assert.String(t, "ApplyResult", snake.Camel("apply_result"))
	assert.String(t, "Response", snake.Camel("response"))
	assert.String(t, "Name2", snake.Camel("name2"))
}
