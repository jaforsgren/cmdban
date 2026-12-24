// Shared file: keep in sync with cmdban/internal/adoclient/auth.go.

package adoclient

import (
	"context"
	"encoding/base64"
	"net/http"
)

const (
	basicAuthPrefix  = "Basic "
	bearerAuthPrefix = "Bearer "
)

// Authorizer adds credentials to a request before it is sent.
type Authorizer interface {
	Authorize(req *http.Request) error
}

type patAuthorizer struct {
	header string
}

// PAT authorizes requests with a personal access token, sent as basic auth with an empty user.
func PAT(token string) Authorizer {
	return patAuthorizer{header: basicAuthPrefix + base64.StdEncoding.EncodeToString([]byte(":"+token))}
}

func (a patAuthorizer) Authorize(req *http.Request) error {
	req.Header.Set(headerAuthorization, a.header)
	return nil
}

// TokenFunc returns a current access token; it is called for every request, so it can renew an
// expiring token.
type TokenFunc func(ctx context.Context) (string, error)

type bearerAuthorizer struct {
	token TokenFunc
}

// Bearer authorizes requests with an OAuth access token from token.
func Bearer(token TokenFunc) Authorizer {
	return bearerAuthorizer{token: token}
}

func (a bearerAuthorizer) Authorize(req *http.Request) error {
	token, err := a.token(req.Context())
	if err != nil {
		return &AuthError{Err: err}
	}
	req.Header.Set(headerAuthorization, bearerAuthPrefix+token)
	return nil
}
