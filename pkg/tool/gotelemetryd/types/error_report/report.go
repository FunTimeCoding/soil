package error_report

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/exception"

type Report struct {
	Service     string                    `json:"service"`
	Version     string                    `json:"version"`
	Host        string                    `json:"host"`
	Level       string                    `json:"level"`
	Message     string                    `json:"message,omitempty"`
	Fingerprint []string                  `json:"fingerprint,omitempty"`
	Tags        map[string]string         `json:"tags,omitempty"`
	Contexts    map[string]map[string]any `json:"contexts,omitempty"`
	Exceptions  []*exception.Exception    `json:"exceptions,omitempty"`
}
