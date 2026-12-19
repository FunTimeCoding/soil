package user

import "time"

func New(
	subject string,
	name string,
	lastVisitTime time.Time,
) *User {
	return &User{Subject: subject, Name: name, LastVisitTime: lastVisitTime}
}
