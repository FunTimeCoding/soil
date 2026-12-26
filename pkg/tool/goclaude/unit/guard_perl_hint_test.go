package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard"
	"testing"
)

func TestPerlInPlaceHintsGoreplace(t *testing.T) {
	for _, command := range []string{
		"perl -pi -e 's/alfa/bravo/' a.go",
		"perl -0pi -e 's/alfa\\n/bravo\\n/' a.go b.go",
		"perl -i.bak -pe 's/alfa/bravo/' a.go",
		"cd pkg && perl -p -i -e 's/alfa/bravo/g' a.go",
		"perl -e 's/alfa/bravo/' -pi a.go",
	} {
		assert.StringContains(t, "goreplace", guard.Hint(command))
	}
}

func TestPerlWithoutInPlaceHintsNothing(t *testing.T) {
	for _, command := range []string{
		"perl -ne 'print if /alfa/' a.go",
		"perl -MList::Util=sum -e 'print sum(1, 2)'",
		"perl -e 'print qq(-i)'",
		"perl -lane 'print $F[0]' a.txt",
		"perl tool.pl --input a.txt",
		"perl tool.pl -i a.txt",
		"perl -e 'print 1' -- -i",
	} {
		assert.String(t, "", guard.Hint(command))
	}
}

func TestPerlInPlaceIsNotBlocked(t *testing.T) {
	assert.String(
		t,
		"",
		guard.BlockReason("darwin", "perl -pi -e 's/alfa/bravo/' a.go"),
	)
}
