package sentry_envelope

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
	"github.com/getsentry/sentry-go"
	"slices"
	"strings"
)

func importReport(v *sentry.Event) *error_report.Report {
	service, version, _ := strings.Cut(v.Release, "@")
	result := error_report.New(service, version)
	result.Host = v.ServerName
	result.Level = string(v.Level)
	result.Message = v.Message
	result.Fingerprint = v.Fingerprint
	result.Tags = v.Tags

	for name, context := range v.Contexts {
		if !slices.Contains(constant.AmbientContexts, name) {
			result.Contexts[name] = context
		}
	}

	for _, e := range slices.Backward(v.Exception) {
		result.Exceptions = append(result.Exceptions, importException(&e))
	}

	return result
}
