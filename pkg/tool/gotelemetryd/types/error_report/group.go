package error_report

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"

func (r *Report) group() []string {
	if len(r.Fingerprint) > 0 {
		return append([]string{constant.FingerprintGroup}, r.Fingerprint...)
	}

	if len(r.Exceptions) == 0 {
		return []string{constant.MessageGroup, r.Message}
	}

	outermost := r.Exceptions[0]
	result := []string{constant.StackGroup, outermost.Type}

	for _, f := range outermost.Stack() {
		result = append(result, f.Module, f.Function)
	}

	return result
}
