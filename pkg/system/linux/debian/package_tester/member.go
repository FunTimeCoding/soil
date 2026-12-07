package package_tester

import (
	"bytes"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/constant"
)

func (p *Tester) member(
	b *bytes.Buffer,
	name string,
	content []byte,
) {
	p.t.Helper()

	if len(name) > constant.DebianArchiveNameLength {
		p.t.Fatalf("member name %q exceeds the ar name field", name)
	}

	if _, e := fmt.Fprintf(
		b,
		"%-16s%-12d%-6d%-6d%-8o%-10d`\n",
		name,
		0,
		0,
		0,
		0o100644,
		len(content),
	); e != nil {
		p.t.Fatalf("member header: %v", e)
	}

	b.Write(content)

	if len(content)%2 == 1 {
		b.WriteString("\n")
	}
}
