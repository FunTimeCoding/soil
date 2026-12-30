package open_remediation

import "time"

func New(
	subject string,
	createTime time.Time,
) *Remediation {
	return &Remediation{Subject: subject, CreateTime: createTime}
}
