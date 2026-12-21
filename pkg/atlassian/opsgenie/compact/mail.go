package compact

import "github.com/funtimecoding/soil/pkg/mail_address"

func Mail(s string) string {
	return mail_address.LocalPart(s)
}
