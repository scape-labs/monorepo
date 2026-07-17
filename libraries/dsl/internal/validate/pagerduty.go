package validate

import "context"

// checkScheduleExists verifies the given PagerDuty schedule ID is reachable
// via the PagerDuty REST API.
//
// TODO: call /schedules/{id} with a PagerDuty API token from the CI secret
// store; cache results for the duration of the CI run.
func checkScheduleExists(_ context.Context, _ string) error {
	return nil
}
