package auth

import "errors"

// ErrInvalidToken is returned when the supplied token cannot be parsed or its
// signature does not verify.
//
// TODO: also return typed errors for ErrExpired, ErrMalformed, ErrUnknownKid.
var ErrInvalidToken = errors.New("auth: invalid token")

// parseToken verifies a JWT and returns the Identity it represents.
//
// TODO: implement using github.com/golang-jwt/jwt/v5 with a JWKS-backed key
// resolver so keys rotate without restarts.
func parseToken(_ string) (Identity, error) {
	return Identity{}, ErrInvalidToken
}

// IssueToken creates a signed JWT for the given Identity.
//
// TODO: pick signing key from config; set iss/aud/exp/iat claims.
func IssueToken(_ Identity, _ []string) (string, error) {
	return "", nil
}
