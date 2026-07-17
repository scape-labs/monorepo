// Package cron is the typed cron DSL ("cronfig") for kit services.
//
// TODO: move real code from scape-labs/kit/cron.
package cron

// Config describes a single scheduled job in a kit service.
//
// TODO: validate CronName is unique per service; require Request + Schedule.
type Config struct {
	// CronName is the job identifier, used in logs, metrics, and leader locks.
	CronName string
	// Request is the typed payload passed to the handler.
	Request any
	// Schedule decides when the job fires.
	Schedule Schedule
	// FailureSemantics controls what happens after a failed run.
	FailureSemantics FailureSemantics
}
