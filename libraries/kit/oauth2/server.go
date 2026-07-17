package oauth2

import "net/http"

// Server is a minimal OAuth2 server scaffold (authorise, token, introspect).
//
// TODO: build on github.com/ory/fosite or roll a hand-rolled PKCE flow.
type Server struct{}

// NewServer returns a Server with the given signing key.
//
// TODO: load RSA/EC keys from PEM files.
func NewServer(_ []byte) *Server { return &Server{} }

// Handler returns the http.Handler that exposes /oauth2/* endpoints.
//
// TODO: implement.
func (s *Server) Handler() http.Handler {
	return http.NotFoundHandler()
}
