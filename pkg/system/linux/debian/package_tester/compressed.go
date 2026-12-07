package package_tester

import (
	"bytes"
	"compress/gzip"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/ulikunitz/xz"
	"io"
)

func (p *Tester) compressed(
	extension string,
	content []byte,
) []byte {
	p.t.Helper()
	var b bytes.Buffer
	var w io.WriteCloser

	switch extension {
	case constant.DebianGnuZipExtension:
		w = gzip.NewWriter(&b)
	case constant.DebianXzExtension:
		x, e := xz.NewWriter(&b)

		if e != nil {
			p.t.Fatalf("xz writer: %v", e)
		}

		w = x
	default:
		return content
	}

	if _, e := w.Write(content); e != nil {
		p.t.Fatalf("compress: %v", e)
	}

	if e := w.Close(); e != nil {
		p.t.Fatalf("compress close: %v", e)
	}

	return b.Bytes()
}
