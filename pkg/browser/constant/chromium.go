package constant

import "time"

const (
	ChromiumTargetTimeout = 10 * time.Second
	ChromiumReloadCheck   = 2 * time.Second

	ChromiumHostEnvironment = "CHROMIUM_HOST"
	ChromiumPortEnvironment = "CHROMIUM_PORT"
	ChromiumDefaultPort     = 9222

	ChromiumBodySelector         = "body"
	ChromiumReadyStateExpression = "document.readyState"

	ChromiumPageTabType   = "page"
	ChromiumIframeTabType = "iframe"

	ChromiumNotationPath = "/json"
	ChromiumVersionPath  = "/json/version"

	ChromiumNoCodeSignClone = "--disable-features=MacAppCodeSignClone"

	ChromiumTabNotFound   = "tab not found"
	ChromiumNotRunning    = "chromium client is not running"
	ChromiumBrowserTab    = "browser tab"
	ChromiumTimeoutFormat = "did not answer within %s"
	ChromiumAsleep        = "a sleeping tab answers once activated"
	ChromiumWakeRemedy    = "wake_tab"
)
