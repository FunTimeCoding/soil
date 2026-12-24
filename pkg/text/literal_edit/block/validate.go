package block

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/text/constant"
	"strings"
)

func (b *Block) Validate() error {
	if b.Search == "" {
		return fmt.Errorf(constant.EmptySearch, b.Number)
	}

	switch b.Opening {
	case constant.SpanMarker:
		if b.Closing == constant.OpenEndMarker && b.End != "" {
			return fmt.Errorf(constant.OpenEndTrailingText, b.Number)
		}

		if b.Closing != constant.OpenEndMarker && b.End == "" {
			return fmt.Errorf(constant.EmptyEnd, b.Number, b.Closing)
		}
	case constant.AppendMarker, constant.PrependMarker:
		if strings.Contains(b.Search, "\n") {
			return fmt.Errorf(constant.MultilineAnchor, b.Number)
		}

		if b.Replace == "" {
			return fmt.Errorf(constant.EmptyInsert, b.Number)
		}
	}

	return nil
}
