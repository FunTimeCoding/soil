package package_tester

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"os"
	"path/filepath"
)

func (p *Tester) Package(
	extension string,
	control string,
) string {
	p.t.Helper()
	var b bytes.Buffer
	b.WriteString(constant.DebianArchiveMagic)
	p.member(&b, "debian-binary", []byte("2.0\n"))
	p.member(&b, "_odd_length", []byte("abc"))
	p.member(
		&b,
		join.Empty(constant.DebianControlMemberPrefix, extension),
		p.compressed(extension, p.controlArchive(control)),
	)
	p.member(
		&b,
		join.Empty(
			constant.DebianContentMemberPrefix,
			constant.DebianGnuZipExtension,
		),
		p.compressed(constant.DebianGnuZipExtension, p.controlArchive("")),
	)
	path := filepath.Join(p.t.TempDir(), "fixture.deb")

	if e := os.WriteFile(path, b.Bytes(), 0o644); e != nil {
		p.t.Fatalf("write package: %v", e)
	}

	return path
}
