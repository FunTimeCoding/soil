package package_tester

import (
	"archive/tar"
	"bytes"
)

func (p *Tester) controlArchive(control string) []byte {
	p.t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	p.archiveFile(
		w,
		"./md5sums",
		"d41d8cd98f00b204e9800998ecf8427e  usr/bin/alfa\n",
	)
	p.archiveFile(w, "./control", control)

	if e := w.Close(); e != nil {
		p.t.Fatalf("tar close: %v", e)
	}

	return b.Bytes()
}
