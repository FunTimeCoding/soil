package error_report

import "fmt"

func (r *Report) Title() string {
	if len(r.Exceptions) == 0 {
		return r.Message
	}

	return fmt.Sprintf("%s: %s", r.Exceptions[0].Type, r.Exceptions[0].Value)
}
