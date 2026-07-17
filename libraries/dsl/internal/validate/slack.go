package validate

import "context"

// checkChannelExists verifies the given Slack channel is reachable via the
// Slack Web API.
//
// TODO: call conversations.info with a bot token from the CI secret store.
func checkChannelExists(_ context.Context, _ string) error {
	return nil
}
