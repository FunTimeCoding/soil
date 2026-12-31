package constant

import "time"

const (
	UnreconciledApplication = "unreconciled_application"

	ApplicationPollClock    = "application_poll"
	ApplicationPollInterval = time.Minute
	ApplicationConcernAge   = 30 * time.Minute

	ApplicationStateFormat = "%s: %s"
	ApplicationListPath    = "/applications"
	ApplicationLinkFormat  = "%s/applications/%s/%s"

	ArgocdLocatorEnvironment = "ARGOCD_LOCATOR"
	FixtureArgocdLocator     = "https://argocd.example"
)
