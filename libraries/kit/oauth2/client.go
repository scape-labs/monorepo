// Package oauth2 provides OAuth2 client and server helpers.
//
// TODO: move real code from scape-labs/kit/oauth2.
package oauth2

import "context"

// Client is the OAuth2 client surface kit services depend on.
//
// TODO: add TokenSource(ctx, scopes) and Refresh handling.
type Client struct{}

// NewClient returns a Client configured for the given issuer.
//
// TODO: read discovery doc from .well-known/openid-configuration.
func NewClient(_ context.Context, issuer string) (*Client, error) {
	return &Client{}, nil
}

// Exchange trades an auth code for a token bundle.
//
// TODO: implement using go.oauth2.
func (c *Client) Exchange(_ context.Context, _ string) (Token, error) {
	return Token{}, nil
}

// Token is the OAuth2 token bundle.
//
// TODO: add AccessToken, RefreshToken, ExpiresAt, Scopes.
type Token struct{}
