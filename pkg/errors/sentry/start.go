package sentry

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/getsentry/sentry-go"
	"net/http"
)

func Start(
	projectName string,
	locator string,
	version string,
	c *http.Client,
) *sentry.Client {
	errors.ExitMissing(projectName, "projectName")
	errors.ExitMissing(locator, "locator")

	if version == "" {
		version = constant.UndefinedVersion
	}

	h := sentry.CurrentHub()
	client, e := sentry.NewClient(
		sentry.ClientOptions{
			Dsn:              locator,
			Environment:      constant.UndefinedEnvironment,
			Release:          release(projectName, version),
			EnableTracing:    true,
			TracesSampleRate: 1.0,
			AttachStacktrace: true,
			DataCollection:   &sentry.DataCollection{},
			BeforeSend:       Enrich,
			HTTPClient:       c,
		},
	)
	errors.Exit(e)
	h.BindClient(client)

	return client
}
