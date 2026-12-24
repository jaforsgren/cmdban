// Shared file: keep in sync with cmdban/internal/adoclient/projects.go.

package adoclient

import (
	"context"
	"fmt"
)

// projectPageSize is the most projects the endpoint returns per page.
const projectPageSize = 200

type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ListProjects returns every project in the organization the token can see.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	projectsURL := fmt.Sprintf("%s/_apis/projects?$top=%d&api-version=%s", c.OrgURL(), projectPageSize, APIVersion)
	return listByContinuationHeader[Project](ctx, c, projectsURL)
}
