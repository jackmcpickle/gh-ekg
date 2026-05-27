package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	ghAPI "github.com/cli/go-gh/v2/pkg/api"
)

// Client abstracts GitHub API access for testability.
type Client interface {
	ListWorkflows(owner, repo string) ([]Workflow, error)
	ListRuns(owner, repo string, page int) ([]Run, error)
	ListJobs(owner, repo string, runID int64) ([]Job, error)
	RateLimit() (*RateLimitInfo, error)
}

// HTTPClient is a thin REST client used in tests with httptest.
type HTTPClient struct {
	http    *http.Client
	baseURL string
}

// NewHTTPClient returns an HTTPClient backed by the given http.Client and base URL.
func NewHTTPClient(httpClient *http.Client, baseURL string) *HTTPClient {
	return &HTTPClient{http: httpClient, baseURL: baseURL}
}

func (c *HTTPClient) get(path string, out interface{}) error {
	resp, err := c.http.Get(c.baseURL + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("github API error: %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *HTTPClient) ListWorkflows(owner, repo string) ([]Workflow, error) {
	var result WorkflowsResponse
	if err := c.get(fmt.Sprintf("/repos/%s/%s/actions/workflows", owner, repo), &result); err != nil {
		return nil, err
	}
	return result.Workflows, nil
}

func (c *HTTPClient) ListRuns(owner, repo string, page int) ([]Run, error) {
	var result RunsResponse
	path := fmt.Sprintf("/repos/%s/%s/actions/runs?per_page=100&page=%d", owner, repo, page)
	if err := c.get(path, &result); err != nil {
		return nil, err
	}
	return result.WorkflowRuns, nil
}

func (c *HTTPClient) ListJobs(owner, repo string, runID int64) ([]Job, error) {
	var result JobsResponse
	path := fmt.Sprintf("/repos/%s/%s/actions/runs/%d/jobs", owner, repo, runID)
	if err := c.get(path, &result); err != nil {
		return nil, err
	}
	return result.Jobs, nil
}

func (c *HTTPClient) RateLimit() (*RateLimitInfo, error) {
	var result rateLimitResponse
	if err := c.get("/rate_limit", &result); err != nil {
		return nil, err
	}
	return &RateLimitInfo{
		Remaining: result.Resources.Core.Remaining,
		ResetAt:   time.Unix(result.Resources.Core.Reset, 0),
	}, nil
}

// GHClient wraps go-gh v2 for production use; handles auth automatically.
type GHClient struct {
	rest *ghAPI.RESTClient
}

// NewGHClient returns a GHClient using the default go-gh REST client.
func NewGHClient() (*GHClient, error) {
	client, err := ghAPI.DefaultRESTClient()
	if err != nil {
		return nil, err
	}
	return &GHClient{rest: client}, nil
}

func (c *GHClient) ListWorkflows(owner, repo string) ([]Workflow, error) {
	var result WorkflowsResponse
	path := fmt.Sprintf("repos/%s/%s/actions/workflows", owner, repo)
	if err := c.rest.Get(path, &result); err != nil {
		return nil, err
	}
	return result.Workflows, nil
}

func (c *GHClient) ListRuns(owner, repo string, page int) ([]Run, error) {
	var result RunsResponse
	path := fmt.Sprintf("repos/%s/%s/actions/runs?per_page=100&page=%d", owner, repo, page)
	if err := c.rest.Get(path, &result); err != nil {
		return nil, err
	}
	return result.WorkflowRuns, nil
}

func (c *GHClient) ListJobs(owner, repo string, runID int64) ([]Job, error) {
	var result JobsResponse
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/jobs", owner, repo, runID)
	if err := c.rest.Get(path, &result); err != nil {
		return nil, err
	}
	return result.Jobs, nil
}

func (c *GHClient) RateLimit() (*RateLimitInfo, error) {
	var result rateLimitResponse
	if err := c.rest.Get("rate_limit", &result); err != nil {
		return nil, err
	}
	return &RateLimitInfo{
		Remaining: result.Resources.Core.Remaining,
		ResetAt:   time.Unix(result.Resources.Core.Reset, 0),
	}, nil
}
