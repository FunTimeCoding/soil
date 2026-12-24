package credential

import "time"

func New(
	identifier string,
	path string,
	title string,
	user string,
	locator string,
	modifyTime time.Time,
) *Credential {
	return &Credential{
		Identifier: identifier,
		Path:       path,
		Title:      title,
		User:       user,
		Locator:    locator,
		ModifyTime: modifyTime,
	}
}
