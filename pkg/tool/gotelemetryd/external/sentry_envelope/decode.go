package sentry_envelope

import (
	"bytes"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
	"github.com/getsentry/sentry-go"
)

// Reference: https://develop.sentry.dev/sdk/foundations/transport/envelopes/
func Decode(b []byte) ([]*error_report.Report, error) {
	header, rest, _ := bytes.Cut(b, []byte("\n"))

	if !json.Valid(header) {
		return nil, validation.New("envelope header is not JSON")
	}

	var result []*error_report.Report

	for len(bytes.TrimSpace(rest)) > 0 {
		v, payload, remaining, e := cut(rest)

		if e != nil {
			return nil, e
		}

		rest = remaining

		if v.Type != constant.EventItem {
			continue
		}

		event := sentry.NewEvent()

		if f := json.Unmarshal(payload, event); f != nil {
			return nil, validation.New("event not decoded: %s", f.Error())
		}

		result = append(result, importReport(event))
	}

	return result, nil
}
