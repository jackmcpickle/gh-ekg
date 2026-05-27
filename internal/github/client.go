package github

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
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
	DownloadRunLog(owner, repo string, runID int64) ([]byte, error)
	RerunRun(owner, repo string, runID int64, failedOnly bool) error
	CancelRun(owner, repo string, runID int64) error
	DispatchWorkflow(owner, repo string, workflowID int64, ref string, inputs map[string]string) error
	GetWorkflowFile(owner, repo, path string) ([]byte, error)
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

func (c *HTTPClient) post(path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest("POST", c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("github API error: %s", resp.Status)
	}
	return resp, nil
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

func (c *HTTPClient) DownloadRunLog(owner, repo string, runID int64) ([]byte, error) {
	resp, err := c.http.Get(c.baseURL + fmt.Sprintf("/repos/%s/%s/actions/runs/%d/logs", owner, repo, runID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github API error: %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func (c *HTTPClient) RerunRun(owner, repo string, runID int64, failedOnly bool) error {
	action := "rerun"
	if failedOnly {
		action = "rerun-failed-jobs"
	}
	resp, err := c.post(fmt.Sprintf("/repos/%s/%s/actions/runs/%d/%s", owner, repo, runID, action), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *HTTPClient) CancelRun(owner, repo string, runID int64) error {
	resp, err := c.post(fmt.Sprintf("/repos/%s/%s/actions/runs/%d/cancel", owner, repo, runID), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *HTTPClient) DispatchWorkflow(owner, repo string, workflowID int64, ref string, inputs map[string]string) error {
	payload := struct {
		Ref    string            `json:"ref"`
		Inputs map[string]string `json:"inputs"`
	}{Ref: ref, Inputs: inputs}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := c.post(fmt.Sprintf("/repos/%s/%s/actions/workflows/%d/dispatches", owner, repo, workflowID), bytes.NewReader(body))
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *HTTPClient) GetWorkflowFile(owner, repo, path string) ([]byte, error) {
	var result ContentResponse
	if err := c.get(fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, path), &result); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(result.Content)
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

func (c *GHClient) DownloadRunLog(owner, repo string, runID int64) ([]byte, error) {
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/logs", owner, repo, runID)
	resp, err := c.rest.Request("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (c *GHClient) RerunRun(owner, repo string, runID int64, failedOnly bool) error {
	action := "rerun"
	if failedOnly {
		action = "rerun-failed-jobs"
	}
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/%s", owner, repo, runID, action)
	return c.rest.Post(path, nil, nil)
}

func (c *GHClient) CancelRun(owner, repo string, runID int64) error {
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/cancel", owner, repo, runID)
	return c.rest.Post(path, nil, nil)
}

func (c *GHClient) DispatchWorkflow(owner, repo string, workflowID int64, ref string, inputs map[string]string) error {
	payload := struct {
		Ref    string            `json:"ref"`
		Inputs map[string]string `json:"inputs"`
	}{Ref: ref, Inputs: inputs}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("repos/%s/%s/actions/workflows/%d/dispatches", owner, repo, workflowID)
	return c.rest.Post(path, bytes.NewReader(body), nil)
}

func (c *GHClient) GetWorkflowFile(owner, repo, path string) ([]byte, error) {
	var result ContentResponse
	if err := c.rest.Get(fmt.Sprintf("repos/%s/%s/contents/%s", owner, repo, path), &result); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(result.Content)
}
