// Shared file: keep in sync with cmdban/internal/adoclient/transport.go.

// Package adoclient is a small Azure DevOps REST client: transport, typed errors, paging, pull
// requests, threads, identities, mentions and HTML/markdown conversion. It imports only the
// standard library so the same files can live in every app that talks to Azure DevOps.
package adoclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// APIVersion is the REST API version every endpoint is called with unless it needs another.
const APIVersion = "7.0"

// DefaultHost is the Azure DevOps Services origin, of the API and of the web UI.
const DefaultHost = "https://dev.azure.com"

const (
	defaultEntitlementsHost = "https://vsaex.dev.azure.com"
	defaultIdentitiesHost   = "https://vssps.dev.azure.com"
)

const (
	ContentTypeJSON      = "application/json"
	ContentTypeJSONPatch = "application/json-patch+json"
)

const (
	requestTimeout = 15 * time.Second
	// maxRetries is how many times a failed idempotent request is repeated.
	maxRetries     = 2
	retryBaseDelay = 500 * time.Millisecond
	// maxRetryAfter caps how long a Retry-After header can make a request wait.
	maxRetryAfter  = 10 * time.Second
	errorBodyLimit = 200

	headerAuthorization = "Authorization"
	headerAccept        = "Accept"
	headerContentType   = "Content-Type"
	headerRetryAfter    = "Retry-After"
)

var retryableStatuses = map[int]bool{
	http.StatusTooManyRequests:     true,
	http.StatusInternalServerError: true,
	http.StatusBadGateway:          true,
	http.StatusServiceUnavailable:  true,
	http.StatusGatewayTimeout:      true,
}

// retryableMethods are the idempotent methods; a POST or PATCH is never repeated, since the first
// attempt may have reached Azure DevOps.
var retryableMethods = map[string]bool{
	http.MethodGet:  true,
	http.MethodHead: true,
}

// Client talks to one Azure DevOps organization, with credentials its Authorizer adds.
type Client struct {
	org              string
	auth             Authorizer
	host             string
	entitlementsHost string
	identitiesHost   string
	retryDelay       time.Duration
	http             *http.Client
}

type Option func(*Client)

// WithHost sends every request, whatever Azure DevOps origin it belongs to, to host. Tests point
// it at an httptest server.
func WithHost(host string) Option {
	return func(c *Client) {
		c.host, c.entitlementsHost, c.identitiesHost = host, host, host
	}
}

// WithRetryDelay replaces the delay before the first retry; each later retry doubles it.
func WithRetryDelay(delay time.Duration) Option {
	return func(c *Client) { c.retryDelay = delay }
}

func New(org string, auth Authorizer, opts ...Option) *Client {
	c := &Client{
		org:              org,
		auth:             auth,
		host:             DefaultHost,
		entitlementsHost: defaultEntitlementsHost,
		identitiesHost:   defaultIdentitiesHost,
		retryDelay:       retryBaseDelay,
		http:             &http.Client{Timeout: requestTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) Organization() string {
	return c.org
}

// OrgURL is the organization's API root, such as https://dev.azure.com/org.
func (c *Client) OrgURL() string {
	return fmt.Sprintf("%s/%s", c.host, url.PathEscape(c.org))
}

// ProjectURL is a project's API root; project is a name or an ID.
func (c *Client) ProjectURL(project string) string {
	return fmt.Sprintf("%s/%s", c.OrgURL(), url.PathEscape(project))
}

// Request is one call to the API. A nil Body sends no body.
type Request struct {
	Method      string
	URL         string
	ContentType string
	Headers     map[string]string
	Body        any
}

// Do sends the request and decodes the JSON response into out, which may be nil to skip decoding.
// It returns the response headers, for callers that need e.g. an ETag or a continuation token.
func (c *Client) Do(ctx context.Context, req Request, out any) (http.Header, error) {
	var body []byte
	if req.Body != nil {
		encoded, err := json.Marshal(req.Body)
		if err != nil {
			return nil, &EncodeError{URL: req.URL, Err: err}
		}
		body = encoded
	}

	var (
		resp *response
		err  error
	)
	for attempt := 0; ; attempt++ {
		resp, err = c.send(ctx, req, body)
		if attempt == maxRetries || !retryableMethods[req.Method] || !shouldRetry(resp, err) {
			break
		}
		if waitErr := sleep(ctx, c.retryWait(resp, attempt)); waitErr != nil {
			return nil, &RequestError{Method: req.Method, URL: req.URL, Err: waitErr}
		}
	}
	if err != nil {
		return nil, err
	}

	if resp.status >= http.StatusBadRequest {
		return resp.header, &HTTPError{Method: req.Method, URL: req.URL, StatusCode: resp.status, Body: truncate(string(resp.body), errorBodyLimit)}
	}
	if out == nil {
		return resp.header, nil
	}
	if err := json.Unmarshal(resp.body, out); err != nil {
		return resp.header, &DecodeError{URL: req.URL, Err: err}
	}
	return resp.header, nil
}

func (c *Client) Get(ctx context.Context, url string, out any) error {
	_, err := c.Do(ctx, Request{Method: http.MethodGet, URL: url}, out)
	return err
}

func (c *Client) Post(ctx context.Context, url string, body, out any) error {
	_, err := c.Do(ctx, Request{Method: http.MethodPost, URL: url, ContentType: ContentTypeJSON, Body: body}, out)
	return err
}

func (c *Client) Put(ctx context.Context, url string, body, out any) error {
	_, err := c.Do(ctx, Request{Method: http.MethodPut, URL: url, ContentType: ContentTypeJSON, Body: body}, out)
	return err
}

func (c *Client) Patch(ctx context.Context, url, contentType string, body, out any) error {
	_, err := c.Do(ctx, Request{Method: http.MethodPatch, URL: url, ContentType: contentType, Body: body}, out)
	return err
}

type response struct {
	status int
	header http.Header
	body   []byte
}

func (c *Client) send(ctx context.Context, req Request, body []byte) (*response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, reader)
	if err != nil {
		return nil, &RequestError{Method: req.Method, URL: req.URL, Err: err}
	}
	if err := c.auth.Authorize(httpReq); err != nil {
		return nil, err
	}
	httpReq.Header.Set(headerAccept, ContentTypeJSON)
	if req.ContentType != "" {
		httpReq.Header.Set(headerContentType, req.ContentType)
	}
	for name, value := range req.Headers {
		httpReq.Header.Set(name, value)
	}

	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, &RequestError{Method: req.Method, URL: req.URL, Err: err}
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, &RequestError{Method: req.Method, URL: req.URL, Err: err}
	}
	return &response{status: httpResp.StatusCode, header: httpResp.Header, body: respBody}, nil
}

func shouldRetry(resp *response, err error) bool {
	var authErr *AuthError
	if errors.As(err, &authErr) {
		return false
	}
	if err != nil {
		return true
	}
	return retryableStatuses[resp.status]
}

// retryWait honours a Retry-After header in seconds, which Azure DevOps sends when it throttles,
// and otherwise backs off exponentially.
func (c *Client) retryWait(resp *response, attempt int) time.Duration {
	if resp != nil {
		if seconds, err := strconv.Atoi(resp.header.Get(headerRetryAfter)); err == nil {
			return min(time.Duration(seconds)*time.Second, maxRetryAfter)
		}
	}
	return c.retryDelay << attempt
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
