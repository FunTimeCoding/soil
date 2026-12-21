package constant

import "time"

const (
	LadybirdDriverPath = "/Applications/Ladybird.app/Contents/MacOS/ladybird-driver"

	LadybirdListenFlag      = "--listen-address"
	LadybirdPortFlag        = "--port"
	LadybirdProfilePathFlag = "--profile-path"
	LadybirdHeadlessFlag    = "--headless"

	LadybirdStorageDirectory = "data"
	LadybirdDatabaseFile     = "Ladybird.db"

	LadybirdStatusRoute  = "/status"
	LadybirdSessionRoute = "/session"
	LadybirdWindowRoute  = "window"
	LadybirdCookieRoute  = "cookie"

	LadybirdWebSocketCapability = "webSocketUrl"
)

const (
	LadybirdTreeMethod            = "browsingContext.getTree"
	LadybirdNavigateMethod        = "browsingContext.navigate"
	LadybirdCaptureMethod         = "browsingContext.captureScreenshot"
	LadybirdEvaluateMethod        = "script.evaluate"
	LadybirdCallMethod            = "script.callFunction"
	LadybirdPreloadMethod         = "script.addPreloadScript"
	LadybirdActionsMethod         = "input.performActions"
	LadybirdReleaseMethod         = "input.releaseActions"
	LadybirdSubscribeMethod       = "session.subscribe"
	LadybirdCreateMethod          = "browsingContext.create"
	LadybirdCloseMethod           = "browsingContext.close"
	LadybirdAddInterceptMethod    = "network.addIntercept"
	LadybirdRemoveInterceptMethod = "network.removeIntercept"
	LadybirdProvideMethod         = "network.provideResponse"
	LadybirdCompleteReadiness     = "complete"
	LadybirdExceptionResult       = "exception"

	LadybirdNavigationStartedEvent = "browsingContext.navigationStarted"
	LadybirdLoadEvent              = "browsingContext.load"
	LadybirdNavigationFailedEvent  = "browsingContext.navigationFailed"
	LadybirdNavigationAbortedEvent = "browsingContext.navigationAborted"
	LadybirdFragmentNavigatedEvent = "browsingContext.fragmentNavigated"
	LadybirdHistoryUpdatedEvent    = "browsingContext.historyUpdated"
	LadybirdMessageEvent           = "script.message"
	LadybirdDestroyedEvent         = "browsingContext.contextDestroyed"
	LadybirdRequestEvent           = "network.beforeRequestSent"

	LadybirdTabType       = "tab"
	LadybirdRequestPhase  = "beforeRequestSent"
	LadybirdBlankPageType = "text/html"
	LadybirdBlankPage     = "<title>cleaning</title>"
	LadybirdBlankLocator  = "about:blank"

	LadybirdKeySource      = "key"
	LadybirdKeyboardSource = "keyboard"
	LadybirdKeyDown        = "keyDown"
	LadybirdKeyUp          = "keyUp"
	LadybirdStringValue    = "string"
	LadybirdChannelValue   = "channel"
	LadybirdArrayValue     = "array"
)

const (
	LadybirdSuccessType = "success"
	LadybirdErrorType   = "error"
	LadybirdEventType   = "event"

	LadybirdNoSuchNode      = "no such node"
	LadybirdNoSuchFrame     = "no such frame"
	LadybirdNoSuchWindow    = "no such window"
	LadybirdInvalidArgument = "invalid argument"
	LadybirdUnknownCommand  = "unknown command"
	LadybirdUnknownError    = "unknown error"

	LadybirdNavigationFailed = "Navigation failed"
	LadybirdConnectionLost   = "Browser connection lost"

	LadybirdNotConnected = "browser not connected"

	LadybirdFixtureSession = "fixture-session"
	LadybirdFixtureAddress = "127.0.0.1:4444"
)

const (
	LadybirdReadLimit = 64 * 1024 * 1024

	LadybirdDriverWait  = 20 * time.Second
	LadybirdDriverPoll  = 100 * time.Millisecond
	LadybirdDriverStop  = 5 * time.Second
	LadybirdSendTimeout = 60 * time.Second
)
