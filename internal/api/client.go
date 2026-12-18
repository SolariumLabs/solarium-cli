// Package api is the client for the Solarium customer API (api/customer-api.yaml).
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultURL = "https://api.zrutechapps.solarium.sh"

type Client struct {
	BaseURL string
	Key     string
	HTTP    *http.Client
}

func New(baseURL, key string) *Client {
	if baseURL == "" {
		baseURL = DefaultURL
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), Key: key, HTTP: &http.Client{Timeout: 3 * time.Minute}}
}

// Error is a non-2xx answer: {statusCode, message}.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("%s (HTTP %d)", e.Message, e.Status) }

type Organization struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

type Parameter struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Secret      bool     `json:"secret"`
	Default     any      `json:"default"`
	Description string   `json:"description"`
	Enum        []any    `json:"enum,omitempty"`
	Minimum     *float64 `json:"minimum,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
}

type Solution struct {
	ID            int         `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	AgentGuide    string      `json:"agentGuide"`
	BasePrice     *string     `json:"basePrice"`
	BillingPeriod string      `json:"billingPeriod"`
	TrialLength   int         `json:"trialLength"`
	Parameters    []Parameter `json:"parameters"`
}

type DeployRequest struct {
	SolutionID int            `json:"solutionId"`
	Parameters map[string]any `json:"parameters"`
	QuoteToken string         `json:"quoteToken,omitempty"`
}

type Quote struct {
	SolutionID    int    `json:"solutionId"`
	SolutionName  string `json:"solutionName"`
	Price         string `json:"price"`
	Currency      string `json:"currency"`
	BillingPeriod string `json:"billingPeriod"`
	TrialLength   int    `json:"trialLength"`
	QuoteToken    string `json:"quoteToken"`
	ExpiresAt     string `json:"expiresAt"`
}

type Deployment struct {
	Instance map[string]any `json:"instance"`
	Price    string         `json:"price"`
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.Key)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode/100 != 2 {
		e := &Error{Status: resp.StatusCode, Message: strings.TrimSpace(string(data))}
		var parsed struct {
			Message any `json:"message"`
		}
		if json.Unmarshal(data, &parsed) == nil && parsed.Message != nil {
			e.Message = fmt.Sprint(parsed.Message)
		}
		if resp.StatusCode == http.StatusUnauthorized {
			e.Message = "the API key was rejected: check SOLARIUM_API_KEY or run `solarium login`"
		}
		return e
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

type Instance struct {
	ID           int            `json:"id"`
	Name         string         `json:"name"`
	SolutionID   int            `json:"solutionId"`
	SolutionName string         `json:"solutionName"`
	Status       string         `json:"status"`
	Output       map[string]any `json:"output"`
}

func (c *Client) Instances(ctx context.Context) ([]Instance, error) {
	var out []Instance
	err := c.do(ctx, http.MethodGet, "/v1/instances", nil, &out)
	return out, err
}

// DeleteInstance deletes an instance permanently. The server refuses unless
// confirm equals name.
func (c *Client) DeleteInstance(ctx context.Context, name, confirm string) (*Instance, error) {
	var out struct {
		Instance Instance `json:"instance"`
	}
	path := "/v1/instances/" + url.PathEscape(name) + "?confirm=" + url.QueryEscape(confirm)
	err := c.do(ctx, http.MethodDelete, path, nil, &out)
	return &out.Instance, err
}

func (c *Client) Whoami(ctx context.Context) (*Organization, error) {
	var out struct {
		Organization Organization `json:"organization"`
	}
	err := c.do(ctx, http.MethodGet, "/v1/whoami", nil, &out)
	return &out.Organization, err
}

func (c *Client) Solutions(ctx context.Context) ([]Solution, error) {
	var out []Solution
	err := c.do(ctx, http.MethodGet, "/v1/solutions", nil, &out)
	return out, err
}

func (c *Client) Quote(ctx context.Context, r DeployRequest) (*Quote, error) {
	r.QuoteToken = ""
	var out Quote
	err := c.do(ctx, http.MethodPost, "/v1/quotes", r, &out)
	return &out, err
}

func (c *Client) Deploy(ctx context.Context, r DeployRequest) (*Deployment, error) {
	var out Deployment
	err := c.do(ctx, http.MethodPost, "/v1/deployments", r, &out)
	return &out, err
}
