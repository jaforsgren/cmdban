// Shared file: keep in sync with cmdban/internal/adoclient/transport_test.go.

package adoclient

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const testOrg = "org"

func testServer(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(testOrg, PAT("secret"), WithHost(srv.URL), WithRetryDelay(0))
}

func TestPATSendsBasicAuthWithAnEmptyUser(t *testing.T) {
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte(":secret"))
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		if got := r.Header.Get("Accept"); got != ContentTypeJSON {
			t.Errorf("Accept = %q", got)
		}
		w.Write([]byte(`{}`))
	})
	if err := c.Get(context.Background(), c.OrgURL(), &struct{}{}); err != nil {
		t.Fatal(err)
	}
}

func TestBearerAsksForATokenOnEveryRequest(t *testing.T) {
	var issued atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer token-") {
			t.Errorf("Authorization = %q, want a bearer token", got)
		}
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	token := func(context.Context) (string, error) {
		return "token-" + string(rune('0'+issued.Add(1))), nil
	}
	c := New(testOrg, Bearer(token), WithHost(srv.URL))
	for range 2 {
		if err := c.Get(context.Background(), c.OrgURL(), nil); err != nil {
			t.Fatal(err)
		}
	}
	if issued.Load() != 2 {
		t.Errorf("tokens issued = %d, want one per request", issued.Load())
	}
}

func TestBearerFailureIsAnAuthErrorAndIsNotRetried(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))
	defer srv.Close()
	errExpired := errors.New("expired")
	var calls int
	token := func(context.Context) (string, error) {
		calls++
		return "", errExpired
	}
	c := New(testOrg, Bearer(token), WithHost(srv.URL), WithRetryDelay(0))

	err := c.Get(context.Background(), c.OrgURL(), nil)
	var authErr *AuthError
	if !errors.As(err, &authErr) || !errors.Is(err, errExpired) {
		t.Fatalf("err = %v, want an AuthError wrapping the token error", err)
	}
	if calls != 1 || requests.Load() != 0 {
		t.Errorf("token calls = %d, requests = %d; want one attempt and nothing sent", calls, requests.Load())
	}
}

func TestHTTPErrorNamesMethodURLAndStatus(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	})
	err := c.Get(context.Background(), c.OrgURL(), &struct{}{})
	if !IsNotFound(err) || IsUnauthorized(err) {
		t.Fatalf("err = %v, want a 404 HTTPError", err)
	}
	for _, part := range []string{"GET", c.OrgURL(), "404", "not found"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q lacks %q", err, part)
		}
	}
}

func TestIsUnauthorizedCoversForbidden(t *testing.T) {
	if !IsUnauthorized(&HTTPError{StatusCode: http.StatusForbidden}) || !IsUnauthorized(&HTTPError{StatusCode: http.StatusUnauthorized}) {
		t.Error("401 and 403 must both count as unauthorized")
	}
}

func TestInvalidJSONIsADecodeError(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})
	var decodeErr *DecodeError
	if err := c.Get(context.Background(), c.OrgURL(), &struct{}{}); !errors.As(err, &decodeErr) {
		t.Fatalf("err = %v, want a DecodeError", err)
	}
}

func TestNilOutSkipsDecoding(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.Header.Get("Content-Type") != ContentTypeJSONPatch {
			t.Errorf("request = %s %q", r.Method, r.Header.Get("Content-Type"))
		}
		w.Write([]byte("not json, but nothing reads it"))
	})
	if err := c.Patch(context.Background(), c.OrgURL(), ContentTypeJSONPatch, []string{"op"}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestUnencodableBodyIsAnEncodeError(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("nothing should be sent")
	})
	var encodeErr *EncodeError
	if err := c.Post(context.Background(), c.OrgURL(), make(chan int), nil); !errors.As(err, &encodeErr) {
		t.Fatalf("err = %v, want an EncodeError", err)
	}
}

func TestGetRetriesThrottlingAndServerErrors(t *testing.T) {
	var requests atomic.Int32
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.Write([]byte(`{"value":1}`))
		}
	})
	var out struct{ Value int }
	if err := c.Get(context.Background(), c.OrgURL(), &out); err != nil || out.Value != 1 {
		t.Fatalf("out = %+v, err = %v; want the third attempt's answer", out, err)
	}
	if requests.Load() != maxRetries+1 {
		t.Errorf("requests = %d, want %d", requests.Load(), maxRetries+1)
	}
}

func TestGetGivesUpAfterMaxRetries(t *testing.T) {
	var requests atomic.Int32
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	})
	err := c.Get(context.Background(), c.OrgURL(), nil)
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("err = %v, want the last 502", err)
	}
	if requests.Load() != maxRetries+1 {
		t.Errorf("requests = %d, want %d", requests.Load(), maxRetries+1)
	}
}

func TestPostIsNeverRetried(t *testing.T) {
	var requests atomic.Int32
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	if err := c.Post(context.Background(), c.OrgURL(), map[string]string{}, nil); err == nil {
		t.Fatal("want the 503")
	}
	if requests.Load() != 1 {
		t.Errorf("requests = %d, want 1", requests.Load())
	}
}

func TestClientErrorsAreNotRetried(t *testing.T) {
	var requests atomic.Int32
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	})
	_ = c.Get(context.Background(), c.OrgURL(), nil)
	if requests.Load() != 1 {
		t.Errorf("requests = %d, want 1", requests.Load())
	}
}

func TestRetryAfterIsCapped(t *testing.T) {
	c := New(testOrg, PAT("x"))
	resp := &response{header: http.Header{"Retry-After": {"3600"}}}
	if got := c.retryWait(resp, 0); got != maxRetryAfter {
		t.Errorf("retryWait = %v, want %v", got, maxRetryAfter)
	}
	if got := c.retryWait(&response{header: http.Header{}}, 1); got != retryBaseDelay*2 {
		t.Errorf("retryWait = %v, want exponential backoff", got)
	}
}

func TestURLsEscapeOrganizationAndProject(t *testing.T) {
	c := New("R&D Org", PAT("x"))
	if got, want := c.ProjectURL("Proj#1"), "https://dev.azure.com/R&D%20Org/Proj%231"; got != want {
		t.Errorf("ProjectURL = %q, want %q", got, want)
	}
}

func TestDoReturnsResponseHeaders(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-Match") != "etag-1" {
			t.Errorf("If-Match = %q", r.Header.Get("If-Match"))
		}
		w.Header().Set("ETag", "etag-2")
		w.Write([]byte(`{}`))
	})
	header, err := c.Do(context.Background(), Request{Method: http.MethodPut, URL: c.OrgURL(), Headers: map[string]string{"If-Match": "etag-1"}}, nil)
	if err != nil || header.Get("ETag") != "etag-2" {
		t.Fatalf("header = %v, err = %v", header, err)
	}
}
