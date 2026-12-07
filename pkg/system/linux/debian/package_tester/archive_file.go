package package_tester

import "archive/tar"

func (p *Tester) archiveFile(
	w *tar.Writer,
	name string,
	content string,
) {
	p.t.Helper()

	if e := w.WriteHeader(
		&tar.Header{
			Name:     name,
			Mode:     0o644,
			Size:     int64(len(content)),
			Typeflag: tar.TypeReg,
		},
	); e != nil {
		p.t.Fatalf("tar header: %v", e)
	}

	if _, e := w.Write([]byte(content)); e != nil {
		p.t.Fatalf("tar content: %v", e)
	}
}
