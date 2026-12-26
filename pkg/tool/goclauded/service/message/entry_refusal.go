package message

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"unicode/utf8"
)

func entryRefusal(
	kind string,
	body string,
) error {
	characters := utf8.RuneCountInString(body)

	if characters <= constant.DeliveryEntryLimit {
		return nil
	}

	return validation.New(
		constant.DeliveryRefused,
		kind,
		characters,
		constant.DeliveryEntryLimit,
	)
}
