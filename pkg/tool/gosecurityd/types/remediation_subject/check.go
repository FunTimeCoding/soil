package remediation_subject

import "github.com/funtimecoding/soil/pkg/errors/validation"

func (s Subject) Check() error {
	if s.Kind() != "" {
		return nil
	}

	return validation.New(
		"subject malformed, expect a CVE identifier, upgrade:<release>:<source>, release:<host>, reboot:<host> or kernel:<host>: %s",
		string(s),
	)
}
