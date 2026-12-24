// Shared file: keep in sync with cmdban/internal/adoclient/errors.go.

package adoclient

import (
	"errors"
	"fmt"
	"net/http"
)

// HTTPError is a request Azure DevOps answered with an error status.
type HTTPError struct {
	Method     string
	URL        string
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("ADO %s %s: %d %s", e.Method, e.URL, e.StatusCode, e.Body)
}

// RequestError is a request that got no answer: it could not be built or sent, or the response
// could not be read.
type RequestError struct {
	Method string
	URL    string
	Err    error
}

func (e *RequestError) Error() string {
	return fmt.Sprintf("ADO %s %s: %v", e.Method, e.URL, e.Err)
}

func (e *RequestError) Unwrap() error { return e.Err }

// EncodeError is a request body that could not be encoded as JSON.
type EncodeError struct {
	URL string
	Err error
}

func (e *EncodeError) Error() string {
	return fmt.Sprintf("ADO encoding request to %s: %v", e.URL, e.Err)
}

func (e *EncodeError) Unwrap() error { return e.Err }

// DecodeError is a response that was not the JSON the endpoint documents.
type DecodeError struct {
	URL string
	Err error
}

func (e *DecodeError) Error() string {
	return fmt.Sprintf("ADO decoding response from %s: %v", e.URL, e.Err)
}

func (e *DecodeError) Unwrap() error { return e.Err }

// AuthError is a request that could not be authorized, such as an OAuth token that could not be
// renewed. It is never retried.
type AuthError struct {
	Err error
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("ADO authorizing request: %v", e.Err)
}

func (e *AuthError) Unwrap() error { return e.Err }

var (
	ErrNoAuthenticatedUser = errors.New("ADO could not resolve the token's user")
	ErrNoAccountName       = errors.New("ADO could not resolve the token user's account name")
)

// IsNotFound reports whether err is Azure DevOps answering 404.
func IsNotFound(err error) bool {
	return hasStatus(err, http.StatusNotFound)
}

// IsUnauthorized reports whether Azure DevOps rejected the token (401 or 403).
func IsUnauthorized(err error) bool {
	return hasStatus(err, http.StatusUnauthorized) || hasStatus(err, http.StatusForbidden)
}

func hasStatus(err error, status int) bool {
	var httpErr *HTTPError
	return errors.As(err, &httpErr) && httpErr.StatusCode == status
}
