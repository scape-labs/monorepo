package cron

// FailureSemantics describes what happens after a job run fails.
//
// TODO: add validation; document defaults in kit/cron/README.
type FailureSemantics struct {
	// MaxRetries before giving up. 0 = no retries.
	MaxRetries int
	// AlertOnFailure triggers a PagerDuty incident after MaxRetries.
	AlertOnFailure bool
	// SkipNextOnFailure skips the next scheduled run if the previous failed.
	SkipNextOnFailure bool
}
