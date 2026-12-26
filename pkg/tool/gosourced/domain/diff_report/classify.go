package diff_report

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/entry"
)

func classify(
	p *entry.Entry,
	mapping map[string]string,
) string {
	body := remap(p.Source.Body, mapping)
	same := p.Source.Key() == p.Target.Key()

	switch {
	case same && remap(p.Source.Signature, mapping) != p.Target.Signature:
		return constant.ClassSignature
	case same && body != p.Target.Body:
		return constant.ClassBody
	case same:
		return constant.ClassUnchanged
	case p.Source.Member() != p.Target.Member():
		return constant.ClassRenamed
	case body == p.Target.Body:
		return constant.ClassMoved
	default:
		return constant.ClassMovedChanged
	}
}
