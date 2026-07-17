// Package auth provides authentication and authorisation primitives.
//
// TODO: move real code from scape-labs/kit/auth; finalise HeaderExtractor.
package auth

import (
	"context"
	"net/http"
)

// Identity is the authenticated principal for a single request.
//
// TODO: add Tenant, Scopes, RawClaims fields.
type Identity struct {
	Subject string
}

// HeaderExtractor pulls an auth token out of an HTTP request.
//
// TODO: support Authorization: Bearer <jwt> and X-API-Key headers.
type HeaderExtractor func(r *http.Request) (string, error)

// Middleware authenticates each request and stashes the Identity on the ctx.
//
// TODO: implement; return 401 on missing/invalid tokens.
func Middleware(extract HeaderExtractor) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok, err := extract(r)
			if err != nil {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			id, err := parseToken(tok) //nolint:govet // placeholder
			if err != nil {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), ctxKeyIdentity{}, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// FromContext returns the Identity attached by Middleware, if any.
//
// TODO: return (Identity{}, false) when no identity is on the context.
func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKeyIdentity{}).(Identity)
	return id, ok
}

type ctxKeyIdentity struct{}
