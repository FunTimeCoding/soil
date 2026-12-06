package user

import "time"

func New(
	subject string,
	name string,
	seenAt time.Time,
) *User {
	return &User{Subject: subject, Name: name, SeenAt: seenAt}
}
