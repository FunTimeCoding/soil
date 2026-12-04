package markup_outline

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (b *Builder) text(
	content string,
	number int,
) {
	for _, c := range content {
		if c == constant.LineBreak {
			b.endLine()
			number++

			continue
		}

		b.append(string(c), number)
	}
}
