// Shared file: keep in sync with cmdban/internal/adoclient/paging.go.

package adoclient

import (
	"context"
	"net/http"
	"net/url"
)

const (
	continuationTokenHeader = "x-ms-continuationtoken"
	continuationTokenParam  = "continuationToken"
)

// valueList is the envelope most list endpoints wrap their items in.
type valueList[T any] struct {
	Value []T `json:"value"`
}

// listByContinuationHeader reads every page of a list endpoint that pages with the
// x-ms-continuationtoken response header, which is passed back as the continuationToken parameter.
func listByContinuationHeader[T any](ctx context.Context, c *Client, pageURL string) ([]T, error) {
	var all []T
	token := ""
	for {
		var page valueList[T]
		header, err := c.Do(ctx, Request{Method: http.MethodGet, URL: withContinuationToken(pageURL, token)}, &page)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Value...)
		token = header.Get(continuationTokenHeader)
		if token == "" {
			return all, nil
		}
	}
}

func withContinuationToken(pageURL, token string) string {
	if token == "" {
		return pageURL
	}
	return pageURL + "&" + continuationTokenParam + "=" + url.QueryEscape(token)
}
