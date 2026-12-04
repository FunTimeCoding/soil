package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/screen"
	"testing"
)

func TestRepaint(t *testing.T) {
	s := screen.New(4, 20)
	_, e := s.Write(
		[]byte(
			"noise\x1b[0m\x1b[2J\x1b[H\x1b[2;1H\x1b[0;25;37;40mDebian\x1b[4;1Hlogin: ",
		),
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"", "Debian", "", "login:"}, s.Lines())
	row, column := s.Cursor()
	assert.Integer(t, 3, row)
	assert.Integer(t, 7, column)
}

func TestPositionClamped(t *testing.T) {
	s := screen.New(3, 10)
	_, e := s.Write([]byte("\x1b[139;1Hlast\x1b[1;99Hx"))
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"         x", "", "last"}, s.Lines())
}

func TestPositionDefaults(t *testing.T) {
	s := screen.New(3, 10)
	_, e := s.Write([]byte("\x1b[2Hx\x1b[;3Hy"))
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"  y", "x", ""}, s.Lines())
}

func TestLineFeedScrolls(t *testing.T) {
	s := screen.New(2, 5)
	_, e := s.Write([]byte("a\r\nb\r\nc"))
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"b", "c"}, s.Lines())
}

func TestSplitWrites(t *testing.T) {
	s := screen.New(3, 10)

	for _, part := range []string{"\x1b[3", ";2Hx\xc3", "\xa9"} {
		_, e := s.Write([]byte(part))
		assert.FatalOnError(t, e)
	}

	assert.Strings(t, []string{"", "", " xé"}, s.Lines())
}

func TestEraseLine(t *testing.T) {
	s := screen.New(1, 10)
	_, e := s.Write([]byte("abcdef\x1b[1;3H\x1b[K"))
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"ab"}, s.Lines())
}

func TestBackspace(t *testing.T) {
	s := screen.New(1, 10)
	_, e := s.Write([]byte("ab\bc"))
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"ac"}, s.Lines())
}
